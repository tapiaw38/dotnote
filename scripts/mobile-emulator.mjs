import { execFileSync } from 'node:child_process'
import { cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { join, resolve } from 'node:path'

const libc = execFileSync('go', ['list', '-m', '-f', '{{.Dir}}', 'modernc.org/libc'], { encoding: 'utf8' }).trim()
const original = readFileSync(join(libc, 'syscall_musl.go'), 'utf8')
const patched = original.replaceAll('unix.Syscall6(', 'emulatorSyscall(').replace(/unix\.Syscall\(([^\n]*)\)/g, 'emulatorSyscall($1, 0, 0, 0)')
if (patched === original || patched.includes('unix.Syscall')) throw new Error('modernc.org/libc changed; review the emulator overlay')

const mapping = `
func emulatorSyscall(n, a, b, c, d, e, f uintptr) (uintptr, uintptr, unix.Errno) {
	const at = ^uintptr(99)
	switch n {
	case 2:
		n, a, b, c, d = 257, at, a, b, c
	case 4:
		n, a, b, c, d = 262, at, a, b, 0
	case 6:
		n, a, b, c, d = 262, at, a, b, 0x100
	case 21:
		n, a, b, c = 269, at, a, b
	case 22:
		n, b = 293, 0
	case 33:
		n, c = 292, 0
	case 82:
		n, a, b, c, d = 264, at, a, at, b
	case 83:
		n, a, b, c = 258, at, a, b
	case 84:
		n, a, b, c = 263, at, a, 0x200
	case 87:
		n, a, b, c = 263, at, a, 0
	case 89:
		n, a, b, c, d = 267, at, a, b, c
	case 90:
		n, a, b, c = 268, at, a, b
	case 92:
		n, a, b, c, d, e = 260, at, a, b, c, 0
	}
	return unix.Syscall6(n, a, b, c, d, e, f)
}
`
const work = resolve('mobile/build/emulator')
const project = join(work, 'dotnote')
const patchedLibc = join(work, 'libc')
rmSync(work, { recursive: true, force: true })
mkdirSync(project, { recursive: true })
cpSync(libc, patchedLibc, { recursive: true })
execFileSync('chmod', ['-R', 'u+w', patchedLibc])
writeFileSync(join(patchedLibc, 'syscall_musl.go'), patched + mapping)
for (const name of ['go.mod', 'go.sum', 'internal']) cpSync(name, join(project, name), { recursive: true })
cpSync('mobile', join(project, 'mobile'), { recursive: true, filter: (path) => path !== join('mobile', 'build') })

const sdk = process.env.ANDROID_HOME ?? join(homedir(), 'Android/Sdk')
const env = {
  ...process.env,
  ANDROID_HOME: sdk,
  ANDROID_NDK_HOME: process.env.ANDROID_NDK_HOME ?? join(sdk, 'ndk/28.2.13676358'),
  JAVA_HOME: process.env.JAVA_HOME ?? '/usr/lib/jvm/java-21-openjdk',
  PATH: `${join(homedir(), 'go/bin')}:${process.env.PATH}`,
}
const run = (command, args) => execFileSync(command, args, { cwd: project, env, stdio: 'inherit' })
run('go', ['mod', 'edit', `-replace=modernc.org/libc=${patchedLibc}`])
run('gomobile', ['bind', '-target=android/amd64', '-androidapi', '24', '-javapkg', 'com.dotnote.core.go', '-trimpath', '-ldflags', '-s -w', '-o', resolve('mobile/build/dotnote-core-emulator.aar'), './mobile'])
rmSync(work, { recursive: true, force: true })
