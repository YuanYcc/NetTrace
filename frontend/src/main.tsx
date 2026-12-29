import { StrictMode, useEffect, useRef, useState } from 'react'
import { createRoot } from 'react-dom/client'
import {
  Activity, ArrowLeft, BookOpen, Check, ChevronRight, CircleHelp, CirclePlay, Clock3, FileText,
  LockKeyhole, Settings2, ShieldCheck, Trash2
} from 'lucide-react'
import type { AppID, Article, Info, Input, Item, Page, Settings } from './types'
import { initial } from './types'
import { api, preview } from './bridge'
import { Fallback, Spinner } from './common'
import { NewCheck, makeInput } from './NewCheck'
import { Result, Share, StepHelp } from './Result'
import { ArticleView, ClearHistory, Guides, Help, Preferences, Running } from './Pages'
import { History, initialFilter } from './History'
import './styles.css'

const titles = {check:'网络诊断',running:'正在诊断',result:'诊断结果',history:'诊断记录',guides:'排查指南',settings:'设置'}
const storageKey='nettrace.prefs.1'

function preferences(): Settings {
  try {
    const v=JSON.parse(localStorage.getItem(storageKey)||'null')
    if (v && ['auto','light','dark'].includes(v.theme) && ['direct','proxy','compare'].includes(v.policy)
      && [3,6,10,15,30].includes(v.timeout) && [0,5,8,15,30,60].includes(v.watch)) {
      return {theme:v.theme,timeout:v.timeout,watch:v.watch,policy:v.policy}
    }
  } catch { /* A restricted WebView may disable persistence. */ }
  return initial
}

function App({info}: {info:Info}) {
  const [settings,setSettings]=useState(preferences)
  const [form,update]=useState(()=>makeInput(info,settings))
  const [page,setPage]=useState<Page>('check')
  const [result,setResult]=useState<Item>()
  const [source,setSource]=useState<'check'|'history'>('check')
  const [items,setItems]=useState<Item[]>([])
  const [filter,setFilter]=useState(initialFilter)
  const [compareOnOpen,setCompareOnOpen]=useState(false)
  const [overlay,open]=useState('')
  const [article,setArticle]=useState<Article>()
  const [query,setQuery]=useState('')
  const [toast,setToast]=useState('')
  const [failure,setFailure]=useState('')
  const [request,setRequest]=useState<Input>()
  const [stopping,setStopping]=useState(false)
  const active=useRef(false)
  const cancelled=useRef(false)
  const content=useRef<HTMLElement>(null)
  const title=useRef<HTMLHeadingElement>(null)
  const toastTimer=useRef<number>(0)
  const running=page==='running'
  const close=()=>{open('');setArticle(undefined)}
  const notify=(text:string)=>{
    clearTimeout(toastTimer.current)
    setToast(text)
    toastTimer.current=window.setTimeout(()=>setToast(''),3000)
  }
  useEffect(()=>{
    const mq=window.matchMedia('(prefers-color-scheme: dark)')
    const refresh=()=>{document.documentElement.dataset.theme=settings.theme==='auto'?(mq.matches?'dark':'light'):settings.theme}
    refresh()
    mq.addEventListener('change',refresh)
    return ()=>mq.removeEventListener('change',refresh)
  },[settings.theme])
  useEffect(()=>{
    content.current?.scrollTo(0,0)
    title.current?.focus({preventScroll:true})
    document.title=titles[page]+' · NetTrace'
  },[page])
  const change=(value:Settings)=>{
    setSettings(value)
    if(value.timeout!==settings.timeout||value.watch!==settings.watch||value.policy!==settings.policy||value===initial){
      update({...form,watch:value.watch,timeout:value.timeout,policy:value.policy})
    }
    try{localStorage.setItem(storageKey,JSON.stringify(value));if(value===initial)notify('已恢复默认设置')}
    catch{notify('本次更改仅在当前窗口生效')}
  }
  const go=(p:Page)=>{if(!active.current){close();setFailure('');setPage(p)}}
  const show=(item:Item,from:'check'|'history',compare=false)=>{
    setCompareOnOpen(compare)
    close()
    setSource(from)
    setResult(item)
    setPage('result')
  }
  const example=async()=>{
    try {show(await api.Example(),page==='history'?'history':'check')} catch {notify('示例加载失败，请重试。')}
  }
  const run=async (input:Input)=>{
    if(active.current)return
    setToast('')
    active.current=true
    cancelled.current=false
    setStopping(false)
    setFailure('')
    setRequest(input)
    setPage('running')
    try{
      const item=await api.Check(input)
      if(!item.report.example){setItems(prev=>[item,...prev].slice(0,12));setFilter(initialFilter)}
      show(item,'check')
    }catch(e){
      setPage('check')
      if(cancelled.current) notify('诊断已停止')
      else setFailure(typeof e==='string'?e:'本次诊断未能完成，请检查目标地址后重试。')
    }finally{active.current=false;setRequest(undefined);setStopping(false)}
  }
  const cancel=async()=>{
    cancelled.current=true
    setStopping(true)
    try{await api.Cancel()}catch{setStopping(false);notify('暂时无法停止，请稍后重试。')}
  }
  const clear=async()=>{
    try{
      await api.Clear();setItems([]);setResult(undefined);setFilter(initialFilter)
      update(makeInput(info,settings))
      close();notify('诊断记录已清空')
    }catch{notify('清空失败，请重试。')}
  }
  const again=()=>{
    if(result && source==='history'&&!result.report.example){
      const r=result.report
      update({...makeInput(info,settings),app:r.app,target:r.target,browser:r.browser,watch:r.watch,policy:r.policy==='all'?'compare':r.policy,launchContext:r.launchContext||'unknown'})
      if(r.wsRequested||r.environments.length>1)notify('请重新确认 WebSocket 路径和 WSL 选项')
    }
    go('check')
  }
  const chooseComparison=(app:AppID)=>{
    if(!result || result.report.example)return
    const r=result.report
    update({...makeInput(info,settings),app,target:r.target,browser:r.browser,
      policy:r.policy==='all'?'compare':r.policy,watch:settings.watch,distro:'',wsPath:'',repoPath:'',launchContext:'unknown'})
    go('check')
    notify('已保留相同目标地址，请确认选项后开始诊断')
  }
  const read=(id:string)=>{
    const a=info.guides.find(g=>g.id===id)||info.guides.find(g=>g.topic===id)
    if(a){setArticle(a);open('article')}
  }
  const section=page==='result'?source:running?'check':page
  return <div className="shell">
    <aside>
      <div className="brand"><img src="./mark.svg" width={34} height={34} alt=""/>NetTrace</div>
      <nav aria-label="主导航">
        {([['check',Activity],['history',Clock3],['guides',BookOpen]] as const).map(([id,Icon])=>
          <button disabled={running} key={id} onClick={()=>go(id)} aria-current={section===id?'page':undefined}>
            <Icon size={19}/><span>{titles[id]}</span>{id==='history'&&items.length>0&&<small aria-hidden>{items.length}</small>}
          </button>)}
      </nav>
      <div className="sidebar-bottom">
        <button className="privacy-card" onClick={()=>open('privacy')}>
          <span className="privacy-heading"><ShieldCheck size={17}/>本地诊断<ChevronRight size={14}/></span>
          <span>不上传报告，不收集遥测</span>
        </button>
        <button className="nav-settings" disabled={running} aria-current={page==='settings'?'page':undefined} onClick={()=>go('settings')}>
          <Settings2 size={19}/><span>设置</span><small aria-hidden>v{info.version}</small>
        </button>
      </div>
    </aside>
    <main ref={content}>
      <div className={'workspace page-'+page}>
        <header className="topbar">
          <div className="title-line">
            {page==='result'&&<button className="icon-button back" aria-label="返回" onClick={()=>go(source)}><ArrowLeft size={21}/></button>}
            <h1 tabIndex={-1} ref={title}>{titles[page]}</h1>
            {preview&&<span className="preview-label">网页预览 · 模拟数据</span>}
          </div>
          <div className="top-tools">
            {page==='check'&&<button className="sample-button" onClick={example}><CirclePlay size={17}/>查看示例</button>}
            {page==='history'&&items.length>0&&<button className="sample-button" onClick={()=>open('clear')}><Trash2 size={15}/>清空记录</button>}
            {page==='result'&&<button className="primary compact" onClick={()=>open('share')}><FileText size={16}/>导出报告</button>}
            {!running&&<button className="icon-button help-button" title={page==='result'?'如何读懂结果':'使用帮助'} aria-label={page==='result'?'如何读懂结果':'使用帮助'}
              onClick={()=>open(page==='result'?'steps':'intro')}><CircleHelp size={20}/></button>}
          </div>
        </header>
        {page==='check'&&<>
          <NewCheck info={info} form={form} update={update} defaultWatch={settings.watch} run={run}
            help={open} failure={failure} dismiss={()=>setFailure('')}/>
          <button type="button" className="below-note" onClick={()=>open('privacy')}><LockKeyhole size={14}/>
            {preview?'网页只展示预设示例。实际诊断请使用 Windows 桌面版。':'只读检查网络设置，未经你操作不会发送或保存报告。'}</button>
        </>}
        {page==='running'&&request&&<Running input={request} info={info} cancel={cancel} stopping={stopping}/>}
        {page==='result'&&result&&<Result key={result.id} compareOnOpen={compareOnOpen} item={result} items={items} choose={chooseComparison} info={info} guide={read} share={()=>open('share')} again={again}/>}
        {page==='history'&&<History info={info} items={items} filter={filter} update={setFilter} select={(i,compare)=>show(i,'history',compare)} back={()=>go('check')} example={example}/>}
        {page==='guides'&&<Guides info={info} read={read} query={query} setQuery={setQuery}/>}
        {page==='settings'&&<Preferences info={info} settings={settings} change={change} privacy={()=>open('privacy')}/>}
      </div>
    </main>
    {overlay==='share'&&result&&<Share item={result} close={close} toast={notify}/>}
    {overlay==='clear'&&<ClearHistory close={close} clear={clear}/>}
    {overlay==='article'&&article&&<ArticleView article={article} close={close}/>}
    {overlay==='steps'&&<StepHelp close={close}/>}
    {['intro','privacy','target','wsl'].includes(overlay)&&<Help topic={overlay} close={close} example={example}/>}
    {toast&&<div className="toast" role="status"><Check size={16}/>{toast}</div>}
  </div>
}

function Root(){
  const [info,setInfo]=useState<Info>()
  const [failure,setFailure]=useState('')
  useEffect(()=>{
    let active=true
    api.Info().then(i=>{if(active)setInfo(i)}).catch(()=>{if(active)setFailure('桌面组件未能加载。请确认从完整的 NetTrace 程序启动，或重新加载。')})
    return ()=>{active=false}
  },[])
  if(failure)return <Fallback message={failure}/>
  if(!info)return <div className="fallback" role="status"><Spinner/>正在加载本地组件</div>
  return <App info={info}/>
}

createRoot(document.getElementById('root')!).render(<StrictMode><Root/></StrictMode>)
