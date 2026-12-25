export type ModalFormProps = {
  title: string
  icon?: string
  form?: boolean
  wide?: boolean
  cancel?: string | null
  locked?: boolean
}

export type ModalFormEmits = {
  close: []
}
