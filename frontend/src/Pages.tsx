import { useEffect, useState } from 'react'
import {
  Activity, ArrowRight, BookOpen, Check, ChevronRight, CircleAlert, CirclePlay, Clock3, FileText,
  Globe2, History as HistoryIcon, KeyRound, Link, LockKeyhole, Monitor, Moon, Network, Radio,
  Search, ShieldCheck, SlidersHorizontal, Sun, Terminal, Trash2, Wifi, X
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import type { Article, Info, Input, Item, Settings, Theme } from './types'
import { initial, topicLabels, envLabels } from './types'
import { AppMark, Modal, Spinner, Switch } from './common'
import { PolicyFields } from './NewCheck'
import { api,preview } from './bridge'
import { parse, appliesToSite } from './target'

export const guideIcons: Record<string,LucideIcon> = {app:Monitor,proxy:Network,dns:Globe2,ws:Radio,wsl:Terminal,tls:KeyRound,tcp:Wifi,http:Link}

export function Guides({ info, read, query, setQuery }:{
  info:Info; read:(id:string)=>void;query:string;setQuery:(s:string)=>void
}) {
  const search=query.trim().toLowerCase()
  const site=search.includes('.') ? parse(search)?.hostname : undefined
  const items=info.guides.filter(a=> appliesToSite(a,site) || [a.title,a.summary,...a.tags,...a.steps,...(a.sites||[]),topicLabels[a.topic]]
    .some(s=>s.toLowerCase().includes(search)))
  return <>
    <div className="search-field">
      <Search size={19}/>
      <input type="search" autoComplete="off" value={query} aria-label="搜索本地攻略" placeholder="搜索应用、域名或错误，如 Git、407、证书"
        onChange={e=>setQuery(e.target.value)}/>
      {query&&<button aria-label="清除搜索" className="icon-button" onClick={()=>setQuery('')}><X size={17}/></button>}
    </div>
    <div className="guide-head"><span>{search?'找到 '+items.length+' 篇攻略':'常见连接问题'}</span>
      <small><BookOpen size={14}/>离线阅读</small></div>
    {items.length===0?<section className="empty card"><Search size={38}/><h2>没有找到相关攻略</h2>
      <p>试试输入更短的关键词，或按应用名称搜索。</p>
      <button className="secondary" onClick={()=>setQuery('')}>查看全部</button></section>:
      <div className="guide-grid">{items.map(a=>{
        const Icon=guideIcons[a.topic]||FileText
        return <button key={a.id} className="article-card card" onClick={()=>read(a.id)}>
          <span className="article-heading"><span className="article-icon">{a.apps?.length===1?<AppMark app={a.apps[0]}/>:<Icon size={19}/>}</span>{topicLabels[a.topic]}<ChevronRight size={17}/></span>
          <strong>{a.title}</strong><span>{a.summary}</span>
        </button>
      })}</div>}
  </>
}

export function ArticleView({article,close}: {article:Article;close:()=>void}) {
  return <Modal title={article.title} onClose={close}>
    <div className="modal-content article-text">
      <p>{article.summary}</p>
      <ol className="steps">{article.steps.map(s=><li key={s}>{s}</li>)}</ol>
      <p className="privacy-note"><BookOpen size={16}/>来自 NetTrace 本地攻略库</p>
    </div>
    <footer><button className="primary" onClick={close}>读完了</button></footer>
  </Modal>
}

export function History({items,select,back,example,info}:{
  items:Item[];select:(i:Item)=>void;back:()=>void;example:()=>void;info:Info
}) {
  return <>
    {items.length===0?
      <div className="empty card">
        <span className="empty-symbol"><HistoryIcon size={42} strokeWidth={1.6}/></span>
        <h2>还没有诊断记录</h2>
        <p>完成一次诊断后，可以在这里重新查看或导出报告。</p>
        <div><button className="secondary" onClick={example}><CirclePlay size={16}/>查看示例</button>
          <button className="primary" onClick={back}>去诊断<ArrowRight size={16}/></button></div>
      </div> :
      <div className="card history-list">{items.map(item=>{
        const r=item.report
        const finding=r.findings[0]
        return <button className="history-row" key={item.id} onClick={()=>select(item)}>
          <AppMark app={r.app}/>
          <span className="history-meta"><strong>{info.apps.find(a=>a.id===r.app)!.name}</strong><small>{r.target}</small></span>
          <span className={'history-finding '+finding.level}><span/>{finding.title}</span>
          <time dateTime={r.created}>{new Date(r.created).toLocaleTimeString('zh-CN',{hour12:false})}</time>
          <ChevronRight size={17}/>
        </button>
      })}</div>
    }
    <div className="muted-note"><Clock3 size={15}/>本次会话仅保留最近 12 次诊断，退出后自动清空。需要保留时请先导出。</div>
  </>
}

declare const __LICENSE__: string

export function Preferences({ settings, change, privacy, info }:{
  settings:Settings;change:(s:Settings)=>void;privacy:()=>void;info:Info
}) {
  const [notices,setNotices]=useState('')
  const licenses=async()=>{
    if (window.go?.main?.Native) {
      try {
        const file=await fetch('./NOTICES.txt')
        if (file.ok) {
          const text=await file.text()
          if(text.startsWith('MIT License')){setNotices(text);return}
        }
      } catch { /* Source builds may lack the packaging step. */ }
    }
    setNotices(__LICENSE__)
  }
  const patch=(s:Partial<Settings>)=>change({...settings,...s})
  return <div className="preferences">
    <section className="card settings-card">
      <div className="card-title"><h2>外观</h2></div>
      <div className="theme-choices" role="group" aria-label="主题">
        {([['light','浅色',Sun],['dark','深色',Moon],['auto','跟随系统',Monitor]] as const).map(([value,label,Icon])=>
          <button key={value} aria-pressed={settings.theme===value} onClick={()=>patch({theme:value as Theme})}>
            <Icon size={18}/>{label}{settings.theme===value&&<Check size={16}/>}
          </button>)}
      </div>
    </section>
    <section className="card settings-card">
      <div className="card-title"><h2>诊断偏好</h2><SlidersHorizontal size={17}/></div>
      <PolicyFields value={settings} patch={patch} defaults/>
      <div className="setting-row"><span><strong>默认观察应用连接</strong><small>只读检查匹配进程的 TCP 状态，不捕获通信内容。</small></span>
        <Switch label="默认观察应用连接" value={!!settings.watch} change={on=>patch({watch:on?8:0})}/></div>
      {!!settings.watch&&<label className="setting-row"><span><strong>默认观测时长</strong><small>需要切换窗口时可以多留几秒。</small></span>
        <select aria-label="默认观测时长" value={settings.watch} onChange={e=>patch({watch:Number(e.target.value)})}>
          {[5,8,15,30,60].map(n=><option key={n} value={n}>{n} 秒</option>)}
        </select></label>}
    </section>
    <section className="card settings-card">
      <div className="setting-row"><span><strong>数据与隐私</strong><small>不上传报告，不启用遥测。攻略库仅使用本地内容。</small></span>
        <button className="text-button" onClick={privacy}>查看说明<ChevronRight size={15}/></button></div>
      <div className="setting-row"><span><strong>NetTrace {info.version}</strong><small>Windows 11 与 WSL 2 · MIT 许可证</small></span>
        <button className="secondary" onClick={()=>change(initial)}>恢复默认设置</button></div>
    </section>
    <button className="text-button" onClick={licenses}><BookOpen size={15}/>开源许可证与第三方声明</button>
    {notices&&<Modal title="开源许可证与第三方声明" wide onClose={()=>setNotices('')}>
      <div className="modal-content"><pre className="report-preview" tabIndex={0}>{notices}</pre></div>
    </Modal>}
    <p className="muted-note"><ShieldCheck size={15}/>只在本机保存这些偏好，不保存诊断地址和结果。</p>
  </div>
}

export function Running({input,cancel,stopping,info}:{input:Input;cancel:()=>void;stopping:boolean;info:Info}){
  const [seconds,setSeconds]=useState(0)
  const [watch,setWatch]=useState({host:input.watch?-1:0,wsl:input.distro&&input.watch?-1:0})
  useEffect(()=>{
    let live=true
    let timer=0
    const start=Date.now()
    const tick=async()=>{
      if(input.watch&&!preview){
        try {
          const state=await api.Progress()
          if(live)setWatch(state)
        }catch { /* A closing window may stop sending progress. */ }
      }
      if(!live)return
      setSeconds(Math.floor((Date.now()-start)/1000))
      timer=window.setTimeout(tick,350)
    }
    timer=window.setTimeout(tick,120)
    return ()=>{live=false;clearTimeout(timer)}
  },[input.watch])
  const app=info.apps.find(a=>a.id===input.app)!.name
  const watching=watch.host>0||watch.wsl>0
  const preparing=watch.host<0||watch.wsl<0
  const timing=(s:number)=>s<0?'准备中':s>0?'观测剩余 '+s+' 秒':'未在观测'
  const heading=preview?'正在载入示例':stopping?'正在停止诊断':watching?'请回到 '+app+' 重试一次':preparing?'正在准备连接观测':'正在检查网络连接'
  const message=preview?'仅演示界面，不访问输入的服务。':watching?'保持这个窗口打开，在出问题的环境中重试。连接状态会显示在报告里。':preparing?'正在查找目标地址，看到重试提示后再切换到应用。':'正在完成选定路径的检查，只发送不带登录信息的请求。'
  return <div className="card running">
    <div className="pulse" aria-hidden><span/><span/><span/><i><Activity size={39}/></i></div>
    <div role="status"><h2>{heading}</h2><p>{message}</p></div>
    {!!input.watch&&!preview&&<div className="time-badges">
      <span>{envLabels[info.platform]} · {timing(watch.host)}</span>
      {input.distro&&<span>WSL 2 · {timing(watch.wsl)}</span>}
    </div>}
    {!preview&&<div className="run-meta"><Globe2 size={16}/><span>{input.target}</span><i/>已用 {seconds} 秒</div>}
    <button className="secondary" disabled={stopping} onClick={cancel}>{stopping?<Spinner/>:<X size={15}/>}停止诊断</button>
  </div>
}

const helpText: Record<string,{ title:string; rows: [LucideIcon,string,string][] }> = {
  intro: {title:'第一次使用 NetTrace',rows:[
    [Globe2,'确认同一个服务','选择遇到问题的应用，核对报错中的域名。能打开官网，不一定代表能访问同一服务的 API。'],
    [Activity,'让问题再发生一次','打开「观察应用连接」，点击开始诊断。看到重试提示后，回到应用重新连接，NetTrace 会观察这段时间里的 TCP 状态。'],
    [FileText,'从第一处差异开始','先看最上方的排查建议，再看每条路径在哪一步失败。导出前检查报告，确认可以分享。'],
  ]},
  target: {title:'如何填写目标服务',rows:[
    [Globe2,'优先使用错误信息里的域名','可直接输入 example.com 或 https://example.com:8443。没有写协议时默认使用 HTTPS。'],
    [ShieldCheck,'不需要密钥、登录信息或私人链接','普通检查只访问根路径，移除查询参数和片段。若需测试 WebSocket，在诊断选项里单独填写公开路径。'],
    [CircleAlert,'浏览器情况由你提供','请以同一地址在浏览器中的结果为准。不确定时保持默认即可。NetTrace 不读取浏览器历史。'],
  ]},
  privacy: {title:'数据与隐私',rows:[
    [LockKeyhole,'诊断由本机完成','不注册、不上传报告、不启用遥测。当前版本的排查攻略随程序提供。只有外观和诊断偏好保存在本机。'],
    [Network,'诊断会产生哪些请求？','只在开始后，按选择的路径解析域名、连接服务和代理。默认比较直连和适用代理，发送匿名 HEAD /。只有指定公开路径才会发起 WebSocket 握手。企业网络可改为「仅适用代理」。'],
    [Monitor,'读取哪些本机信息？','查看当前环境的网络设置、应用相关网络配置，以及同用户匹配进程的 TCP 连接。不读取浏览器记录、进程命令行或网络通信内容。'],
    [ShieldCheck,'报告由你决定是否分享','最近 12 次记录仅在内存中保留。默认隐藏目标地址，复制和保存之前可预览。']
  ]},
  wsl:{title:'WSL 2 对照',rows:[
    [Terminal,'在 Windows 中选择发行版','需要在 Windows 11 上运行完整版，并已安装可用的 WSL 2 Linux 发行版。安装或升级后请重新打开 NetTrace。'],
    [Monitor,'需要时才启动','开启对照并开始诊断后，才会在所选发行版中运行临时助手。它会独立检查该环境，不会更改网络设置。'],
  ]},
}

export function Help({topic,close,example}:{topic:string;close:()=>void;example:()=>void}){
  const help=helpText[topic]
  return <Modal title={help.title} onClose={close}>
    <div className="modal-content help-list">
      {help.rows.map(([Icon,title,text])=><div key={title}>
        <span className="option-icon"><Icon size={20}/></span><div><h3>{title}</h3><p>{text}</p></div>
      </div>)}
    </div>
    <footer>{topic==='intro'&&<button className="secondary" onClick={example}><CirclePlay size={16}/>查看示例</button>}
      <button className="primary" onClick={close}>知道了</button></footer>
  </Modal>
}

export function ClearHistory({ close, clear }:{close:()=>void;clear:()=>void}) {
  return <Modal title="清空诊断记录？" onClose={close}>
    <div className="modal-content"><p>本次会话里的报告将从内存中删除，已保存到文件的报告不受影响。</p></div>
    <footer><button className="secondary" onClick={close}>取消</button>
      <button className="primary destructive" onClick={clear}><Trash2 size={16}/>清空记录</button></footer>
  </Modal>
}
