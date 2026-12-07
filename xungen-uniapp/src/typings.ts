// uni.uploadFile 文件上传参数
type IUniUploadFileOptions = {
  file?: File
  files?: UniApp.UploadFileOptionFiles[]
  filePath?: string
  name?: string
  formData?: any
}

type IUserInfo = {
  id: number
  username?: string
  nickname?: string
  gender?: string
  avatar?: string
  cellphone?: string
  email?: string
  state?: string
  token?: string
  openid?: string
  role?: string
}
