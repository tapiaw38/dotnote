import { lineOf, parseScript, scriptBlocks, sourceFiles, ts } from './frontend-sources.mjs'

const contractMacros = ['defineProps', 'defineEmits', 'defineExpose']
const sharedTypeOwners = /^(services|stores|composables|utils)\//
const domGlobals = ['document', 'window', 'navigator', 'innerHeight', 'innerWidth', 'localStorage']
const serviceDomGlobals = ['document', 'navigator', 'innerHeight', 'innerWidth', 'localStorage']

function importSpecifiers(source) {
  return source.statements
    .filter((node) => (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) && node.moduleSpecifier)
    .map((node) => ({
      node,
      specifier: node.moduleSpecifier.text,
      typeOnly: Boolean(node.importClause?.isTypeOnly || node.isTypeOnly),
    }))
}

function isGlobalIdentifier(node, names) {
  if (!ts.isIdentifier(node) || !names.includes(node.text)) return false
  const parent = node.parent
  if (ts.isPropertyAccessExpression(parent) && parent.name === node) return false
  return !ts.isPropertyAssignment(parent) && !ts.isPropertySignature(parent)
}

function returnsStore(node, source, storeNames) {
  if (!node) return false
  if (storeNames.has(node.getText(source))) return true
  if (!ts.isCallExpression(node)) return false
  const target = ts.isCallExpression(node.expression) ? node.expression.expression : node.expression
  return ts.isIdentifier(target) && /^use\w+Store$/.test(target.text)
}

function scriptViolations(file, block, report) {
  const source = parseScript(block.content)
  const at = (node, rule) => report(block.offset + node.getStart(source), rule)
  const inService = file.name.startsWith('services/')
  const storeNames = new Set()

  for (const { node, specifier, typeOnly } of importSpecifiers(source)) {
    if (specifier.includes('wailsjs/') && !inService) at(node, 'wailsjs import outside services')
    if (!specifier.includes('services/')) continue
    if (file.name.endsWith('.vue')) at(node, 'component imports a service')
    if (file.name.startsWith('stores/') && !typeOnly) at(node, 'store imports a service')
  }

  const visit = (node) => {
    if (!inService && ts.isPropertyAccessExpression(node) && /^window\.(go|runtime)$/.test(node.getText(source))) {
      at(node, 'window bindings outside services')
    }
    if (node.kind === ts.SyntaxKind.AnyKeyword) at(node, 'any')
    if (ts.isCallExpression(node) && contractMacros.includes(node.expression.getText(source))) {
      const [type] = node.typeArguments ?? []
      const expose = node.expression.getText(source) === 'defineExpose'
      const inline = expose ? !type || ts.isTypeLiteralNode(type) : (type && ts.isTypeLiteralNode(type)) || node.arguments.length
      if (inline) at(node, 'inline component contract')
    }
    if (file.name.startsWith('stores/') && isGlobalIdentifier(node, domGlobals)) at(node, 'store touches the DOM')
    if (inService && isGlobalIdentifier(node, serviceDomGlobals)) at(node, 'service touches the DOM')
    if (file.name.startsWith('composables/')) {
      if (ts.isVariableDeclaration(node) && node.initializer && /^use\w+Store\b/.test(node.initializer.getText(source))) {
        storeNames.add(node.name.getText(source))
      }
      if (ts.isReturnStatement(node) && node.expression && ts.isObjectLiteralExpression(node.expression)) {
        for (const property of node.expression.properties) {
          const value = ts.isShorthandPropertyAssignment(property) ? property.name : property.initializer
          if (returnsStore(value, source, storeNames)) at(property, 'composable returns a store')
        }
      }
      if (ts.isReturnStatement(node) && returnsStore(node.expression, source, storeNames)) {
        at(node, 'composable returns a store')
      }
    }
    ts.forEachChild(node, visit)
  }
  visit(source)

  for (const statement of source.statements) {
    if (file.name.startsWith('composables/') && ts.isVariableStatement(statement)) {
      if (!(statement.declarationList.flags & ts.NodeFlags.Const)) at(statement, 'mutable module state in composable')
    }
    const declaresType = ts.isTypeAliasDeclaration(statement) || ts.isInterfaceDeclaration(statement)
    const exported = declaresType && statement.modifiers?.some((item) => item.kind === ts.SyntaxKind.ExportKeyword)
    const serviceContract = ts.isTypeAliasDeclaration(statement) && ts.isTypeQueryNode(statement.type)
    if (exported && !serviceContract && sharedTypeOwners.test(file.name)) at(statement, 'shared type outside types/')
  }
}

const report = process.argv.includes('--report')
let count = 0
for (const file of sourceFiles()) {
  for (const block of scriptBlocks(file)) {
    scriptViolations(file, block, (offset, rule) => {
      count += 1
      console.log(`${file.label}:${lineOf(file.text, offset)}: ${rule}`)
    })
  }
}
console.log(`frontend architecture violations: ${count}`)
if (count && !report) process.exit(1)
