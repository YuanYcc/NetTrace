import type { Comparison, Format, Info, Input, Item } from './types'

declare const __EXAMPLE__: { info: Info; item: Item; md: string; named: string; brief: string; namedBrief: string } | null

interface Session {
  Info(): Promise<Info>
  Example(): Promise<Item>
  Check(req: Input): Promise<Item>
  Progress(): Promise<{host:number;wsl:number}>
  Cancel(): Promise<boolean>
  Clear(): Promise<void>
  Export(id: string, format: Format, reveal: boolean): Promise<string>
  Compare(a:string,b:string): Promise<Comparison>
  ExportComparison(a:string,b:string,format:Format,reveal:boolean,english:boolean):Promise<string>
}

interface Native {
  Save(id: string, format: Format, reveal: boolean): Promise<boolean>
  Copy(id: string, format: Format, reveal: boolean): Promise<void>
  SaveComparison(a:string,b:string,format:Format,reveal:boolean,english:boolean):Promise<boolean>
  CopyComparison(a:string,b:string,format:Format,reveal:boolean,english:boolean):Promise<void>
  SelectRepo():Promise<string>
}

declare global {
  interface Window {
    go?: { app: { Session: Session }; main?: { Native: Native } }
  }
}

const sample = __EXAMPLE__
export const preview = Boolean(sample)
const desktop = () => {
  const host = window.go?.app?.Session
  if (!host) throw new Error('未能连接本机诊断引擎，请重新打开 NetTrace 桌面版。')
  return host
}
let cancelPreview: (() => void) | undefined
export const api: Session = {
  Info: async () => sample ? sample.info : desktop().Info(),
  Example: async () => sample ? sample.item : desktop().Example(),
  Check: async req => {
    if (!sample) return desktop().Check(req)
    return new Promise<Item>((resolve, reject) => {
      const t = setTimeout(() => { cancelPreview = undefined; resolve(sample.item) }, 1200)
      cancelPreview = () => { clearTimeout(t); cancelPreview = undefined; reject(new Error('诊断已停止')) }
    })
  },
  Progress: async () => sample ? {host:0,wsl:0} : desktop().Progress(),
  Cancel: async () => {
    if (!sample) return desktop().Cancel()
    cancelPreview?.()
    return true
  },
  Clear: async () => { if (!sample) await desktop().Clear() },
  Compare: async (a,b) => desktop().Compare(a,b),
  ExportComparison: async (a,b,format,reveal,english) => desktop().ExportComparison(a,b,format,reveal,english),
  Export: async (id, format, reveal) => {
    if (!sample) return desktop().Export(id, format, reveal)
    if (format === 'brief') return reveal ? sample.namedBrief : sample.brief
    if (format === 'md') return reveal ? sample.named : sample.md
    return JSON.stringify({ ...sample.item.report, target: reveal ? sample.item.report.target : undefined }, null, 2)
  },
}
export async function copy(id: string, format: Format, reveal: boolean, other?:string, english=false) {
  if(other){
    if(window.go?.main?.Native) return window.go.main.Native.CopyComparison(id,other,format,reveal,english)
    return navigator.clipboard.writeText(await api.ExportComparison(id,other,format,reveal,english))
  }
  if (window.go?.main?.Native) return window.go.main.Native.Copy(id, format, reveal)
  return navigator.clipboard.writeText(await api.Export(id, format, reveal))
}
export async function save(id: string, format: Format, reveal: boolean, other?:string, english=false) {
  if (window.go?.main?.Native) return other ? window.go.main.Native.SaveComparison(id,other,format,reveal,english) : window.go.main.Native.Save(id, format, reveal)
  const data = other ? await api.ExportComparison(id,other,format,reveal,english) : await api.Export(id, format, reveal)
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([data], {type: 'text/plain;charset=utf-8'}))
  link.download = 'NetTrace-' + (other?'comparison':id === 'example' ? 'example' : 'report') + (format==='brief'?'-brief.md':'.'+format)
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
  return true
}
