export type AppID = 'codex' | 'claude' | 'git' | 'custom'
export type Browser = 'yes' | 'no' | 'unknown'
export type Policy = 'compare' | 'direct' | 'proxy' | 'all'
export type Theme = 'light' | 'dark' | 'auto'
export interface Input {
  app: AppID; target: string; browser: Browser; wsPath: string
  policy: Policy; timeout: number; watch: number; distro: string
}
export interface Spec { id: AppID; name: string; targets: string[] }
export interface Article {
  id: string; topic: string; title: string; summary: string; steps: string[]
  tags: string[]; apps?: AppID[]; sites?: string[]
}
export interface Info {
  version: string; platform: string; distros: string[]; apps: Spec[]; guides: Article[]
}
export type StageKey = 'dns' | 'tcp' | 'proxy' | 'tls' | 'http' | 'ws'
export interface Stage {
  state: 'ok' | 'fail' | 'skip' | 'notice'; code?: string; ms?: number; http?: number
}
export interface Route extends Record<StageKey, Stage> {
  name: string; ipv4?: string; ipv6?: string; loopback?: boolean; bypassed?: boolean
}
export interface Environment {
  kind: string; error?: string; routes: Route[] | null
  config: { proxies: string[] | null; bypassed: string[] | null; notes: string[] | null
    certs: { source: string; state: string }[] | null }
  observed: { state: string; processes: number; partial: boolean
    matches: { scope: string; state: string }[] | null }
}
export interface Finding {
  code: string; level: 'ok' | 'warning' | 'info' | 'error'; title: string
  detail: string; steps: string[]; guide: string; environment?: string; route?: string
}
export interface Report {
  version: string; created: string; duration: number; app: AppID; browser: Browser
  target: string; trimmed: boolean; scheme: string; policy: Policy; wsRequested: boolean
  watch: number; environments: Environment[]; findings: Finding[]; example?: boolean
}
export interface Item { id: string; report: Report }
export type Format = 'md' | 'json'
export type Page = 'check' | 'history' | 'guides' | 'settings' | 'result' | 'running'
export interface Settings { theme: Theme; timeout: number; watch: number; policy: Policy }
export const initial: Settings = {theme:'light',timeout:6,watch:8,policy:'compare'}
export const policyLabels: Record<Policy,string> = {
  compare:'直连与适用代理', direct:'仅直连', proxy:'仅适用代理', all:'全部路径（含代理例外）',
}
export const browserLabels: Record<Browser,string> = {yes:'能打开',no:'打不开',unknown:'不确定'}
export const envLabels: Record<string,string> = {windows:'Windows',linux:'Linux',wsl:'WSL 2',darwin:'macOS'}
export const routeLabels: Record<string,string> = {direct:'直连',env:'环境代理',git:'Git 代理',claude:'Claude 代理',system:'系统代理'}
export const topicLabels: Record<string,string> = {app:'应用',proxy:'代理',dns:'DNS',tls:'证书',wsl:'WSL',ws:'WebSocket',tcp:'TCP',http:'HTTP'}
