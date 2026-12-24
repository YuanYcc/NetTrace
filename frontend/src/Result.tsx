import { useEffect, useState } from 'react'
import {
  ArrowRight, BookOpen, Check, ChevronRight, CircleAlert, CircleCheck, CircleHelp, CircleMinus, CircleX, Copy, Download,
  FileText, Globe2, Info, MonitorDot, RefreshCcw, ShieldCheck, TriangleAlert
} from 'lucide-react'
import { Compare } from './Compare'
import { parse, appliesToSite } from './target'
import { api, copy, save } from './bridge'
import { AppMark, Modal, Spinner } from './common'
import type { AppID, Environment, Finding, Format, Info as Metadata, Item, Route, StageKey } from './types'
import { browserLabels, envLabels, routeLabels, launchLabels, gitContextLabels, environmentErrorLabels } from './types'

const names: Record<StageKey,string> = {dns:'DNS',tcp:'TCP',proxy:'代理',tls:'TLS',http:'HTTP',ws:'WebSocket'}
const meaning: Record<StageKey,string> = {
  dns:'把域名解析成地址',tcp:'建立到远端的连接',proxy:'建立代理通道',
  tls:'验证加密连接与证书',http:'匿名请求网站根路径',ws:'在指定路径上检查升级握手',
}
const observations: Record<string,string> = {
  disabled:'未开启进程观测', not_running:'未发现匹配的应用进程', no_match:'窗口内未匹配到连接',
  observed:'已匹配到 TCP 连接', unavailable:'没有足够的可见连接信息', cancelled:'观测已停止'
}
const notes: Record<string,string> = {
  bypass:'有代理路径命中例外规则',system_env_diff:'系统与环境代理不同', credentials_omitted:'未发送代理凭据',
  git_missing:'未检测到 Git 可执行文件',git_insecure:'Git 证书验证设置需核对',git_unreadable:'部分 Git 配置不可读',
  git_proxy_off:'Git 配置中已禁用代理',pac:'检测到自动配置脚本，未执行',env_conflict:'代理变量的大小写配置不一致',
  system_unreadable:'无法读取 Windows 代理设置',claude_unreadable:'未能读取 Claude Code 用户设置'
}
const matches: Record<string,string> = {established:'已建立',connecting:'正在连接',other:'其他状态'}
const family: Record<string,string> = {ok:'通过',tcp_refused:'被拒绝',tcp_failed:'未连接',tcp_timeout:'超时',skip:'未验证'}
const levels = {ok:CircleCheck, info:Info, warning:TriangleAlert, error:CircleX}
const stateText = {ok:'通过', fail:'失败', skip:'未验证', notice:'有响应'}
const stateIcon = {ok:CircleCheck, fail:CircleX, skip:CircleMinus, notice:CircleAlert}

function Cell({ route, field, plain }: {route:Route; field:StageKey; plain:boolean}) {
  const stage=route[field]
  if (field==='proxy'&&route.name==='direct'||field==='tls'&&plain||stage.code==='ip_literal') {
    return <td><span className="na" title={stage.code==='ip_literal'?'已是 IP 地址，无需解析':'不适用'}>—</span></td>
  }
  const Status=stateIcon[stage.state]
  const display=stage.http && (field==='http'||field==='ws'||stage.state==='fail')?stage.http:stateText[stage.state]
  return <td>
    <span className={'stage '+stage.state} title={[meaning[field],stateText[stage.state],stage.ms?stage.ms+' ms':'',stage.code].filter(Boolean).join(' · ')}>
      <Status size={15} aria-hidden/>{display}
    </span>
  </td>
}

function Details({ env }: { env: Environment }) {
  const observed=env.observed
  const cfg=env.config
  const proxies=cfg.proxies?.map(p=>routeLabels[p]).join('、')||'未检测到手动代理'
  return <div className="evidence">
    <div className="evidence-header">
      <strong>{envLabels[env.kind]}</strong>
      <span className={observed.state==='observed'?'success':''}>{observations[observed.state]}{observed.partial?'（观测不完整）':''}</span>
    </div>
    {!!observed.matches?.length && <p>远端匹配　{observed.matches.map(m=>
      (m.scope==='target'?'目标地址':'代理地址')+' · '+matches[m.state]).join('，')}</p>}
    <p>代理来源　{proxies}</p>
    {cfg.gitContext&&<p>Git 配置范围　{gitContextLabels[cfg.gitContext]}</p>}
    {env.routes?.map(r=>r.targetDNS?<p key={'dns'+r.name}>{routeLabels[r.name]}　目标 DNS：{r.dnsMode==='proxy'?'代理端解析（本机未验证）':'本机解析'} · {stateText[r.targetDNS.state]} {r.targetDNS.code}</p>:null)}
    {!!cfg.bypassed?.length && <p>命中例外　{cfg.bypassed.map(p=>routeLabels[p]).join('、')}</p>}
    {cfg.certs?.map(c=><p key={c.source}>证书设置　{c.source} · {c.state==='missing'?'文件不可用':c.state==='unchecked'?'已指定，未检查文件':'已指定'}</p>)}
    {cfg.notes?.filter(n=>n!=='bypass').map(n=><p key={n}>{notes[n]||n}</p>)}
    {env.routes?.map(r=>r.ipv4&&r.ipv6?<p key={r.name}>{routeLabels[r.name]}　IPv4 {family[r.ipv4]} · IPv6 {family[r.ipv6]}</p>:null)}
  </div>
}

function Advice({ finding:f, guide, related }: {finding:Finding;guide:(id:string)=>void;related?:{id:string;name:string}}) {
  return <>
    <p>{f.detail}</p>
    <ol className="steps">{f.steps.map(s=><li key={s}>{s}</li>)}</ol>
    <div className="advice-links">
      <button className="text-button" onClick={()=>guide(f.guide)}><BookOpen size={15}/>阅读相关攻略<ArrowRight size={14}/></button>
      {related && <button className="text-button" onClick={()=>guide(related.id)}>{related.name} 排查指南<ChevronRight size={15}/></button>}
    </div>
  </>
}

function locationOf(f:Finding) {
  return [envLabels[f.environment||''],routeLabels[f.route||'']].filter(Boolean).join(' · ')
}

export function Result({item,items,choose,info,guide,share,again}:{
  item:Item;items:Item[];choose:(a:AppID)=>void;info:Metadata;guide:(id:string)=>void;share:()=>void;again:()=>void
}) {
  const [pair,setPair]=useState<Item>()
  const [notice,setNotice]=useState('')
  useEffect(()=>{if(notice){const t=window.setTimeout(()=>setNotice(''),3000);return ()=>window.clearTimeout(t)}},[notice])
  const r=item.report
  const top=r.findings[0]
  const Icon=levels[top.level]
  const title=info.apps.find(a=>a.id===r.app)!.name
  const fields=Object.keys(names) as StageKey[]
  const site=parse(r.target)?.hostname
  const specific=info.guides.find(a=>a.apps?.includes(r.app)) || info.guides.find(a=>appliesToSite(a,site))
  const related=specific && {id:specific.id,name:info.apps.find(a=>specific.apps?.includes(a.id))?.name || '网站'}
  return <div className="result-content">
    {r.example&&<div role="status" className="example-banner"><Info size={17}/>示例报告 · 以下均为模拟数据，未实际检测你的设备。</div>}
    <div className="result-summary">
      <AppMark app={r.app}/><strong>{title}</strong><span className="origin">{r.target}</span>
      <span className="browser-answer"><Globe2 size={15}/>浏览器{browserLabels[r.browser]==='不确定'?'情况不确定':browserLabels[r.browser]}（自述）</span>
      <span className="runtime">{(r.duration/1000).toFixed(1)} 秒</span>
      {r.launchContext&&r.launchContext!=='unknown'&&<span className="browser-answer">启动方式（自述）：{launchLabels[r.launchContext]}</span>}
    </div>
    {r.trimmed&&<p className="subtle">已移除路径、参数和片段，仅检测服务根地址。</p>}
    <section className={'insight '+top.level}>
      <div className="finding-icon"><Icon size={21}/></div>
      <div className="finding-content">
        <h2>{top.title}</h2>
        {locationOf(top)&&<span className="finding-location">{locationOf(top)}</span>}
        <Advice finding={top} guide={guide} related={related}/>
      </div>
    </section>
    <Compare key={item.id} current={item} items={items} info={info} choose={choose} exportPair={setPair}/>
    {pair&&<Share item={item} other={pair} close={()=>setPair(undefined)} toast={setNotice}/>}
    {notice&&<div className="toast" role="status"><Check size={16}/>{notice}</div>}
    <section className="card results-panel">
      <div className="card-title"><h2>连接路径对照</h2><span className="chip">独立探针</span></div>
      <div className="table-wrap" tabIndex={0} role="region" aria-label="连接步骤对照表">
        <table>
          <thead><tr><th scope="col">环境与路径</th>{fields.map(k=><th scope="col" title={meaning[k]} key={k}>{names[k]}</th>)}</tr></thead>
          <tbody>
            {r.environments.map(e=>e.error?
              <tr key={e.kind}><th scope="row">{envLabels[e.kind]}</th><td colSpan={6}>{environmentErrorLabels[e.error]||'未取得该环境的诊断结果'}</td></tr>:
              e.routes?.map(route=><tr key={e.kind+route.name}>
                <th scope="row">{envLabels[e.kind]} <span>· {routeLabels[route.name]}{route.bypassed?'（例外）':''}</span></th>
                {fields.map(k=><Cell key={k} field={k} route={route} plain={r.scheme==='http'}/>)}
              </tr>))}
          </tbody>
        </table>
      </div>
      <p className="table-note">代理行的 DNS 和 TCP 测试的是代理本身。「—」表示无需检查。{!r.wsRequested?'未指定 WebSocket 路径，已跳过握手。':''}</p>
    </section>
    <section className="card results-panel">
      <div className="card-title"><h2><MonitorDot size={18}/>应用连接与配置</h2><span className="chip">{r.watch?'观测 '+r.watch+' 秒':'只读配置'}</span></div>
      {r.environments.filter(e=>!e.error||e.error==='no_proxy').map(e=><Details env={e} key={e.kind}/>)}
      <p className="table-note">配置来自本次启动环境和可读取的设置。{r.watch?'仅匹配同用户的进程名和远端地址，可能遗漏短连接或由 Node 启动的应用。':''}探针和 TCP 状态都无法证明应用已经登录或请求成功。</p>
    </section>
    {r.findings.length>1&&<section className="card secondary-findings">
      <h2>其他线索 <span>{r.findings.length-1}</span></h2>
      {r.findings.slice(1).map((f,i)=><details key={i}>
        <summary><ChevronRight size={16}/>{f.title}<span>{locationOf(f)}</span></summary>
        <div><Advice finding={f} guide={guide}/></div>
      </details>)}
    </section>}
    <div className="result-footer">
      <button className="secondary" onClick={again}><RefreshCcw size={16}/>{r.example?'返回诊断页':'重新诊断'}</button>
      <button className="primary" onClick={share}><FileText size={17}/>导出报告</button>
    </div>
  </div>
}

export function Share({item,other,close,toast}: {item:Item;other?:Item;close:()=>void;toast:(s:string)=>void}) {
  const [english,setEnglish]=useState(false)
  const [format,setFormat]=useState<Format>('md')
  const [reveal,setReveal]=useState(false)
  const [text,setText]=useState('')
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const [copied,setCopied]=useState(false)
  useEffect(()=>{
    let live=true
    setText('');setCopied(false);setError('')
    const request=other?api.ExportComparison(item.id,other.id,format,reveal,english):api.Export(item.id,format,reveal)
    request.then(s=>{if(live)setText(s)}).catch(()=>{if(live)setError('预览失败，请返回后重试。')})
    return ()=>{live=false}
  },[format,reveal,item.id,other?.id,english])
  const doExport=async(asFile:boolean)=>{
    setBusy(true);setError('')
    try{
      if(asFile){
        if(await save(item.id,format,reveal,other?.id,english)){close();toast('报告已保存')}
      }else{
        await copy(item.id,format,reveal,other?.id,english)
        setCopied(true)
      }
    }catch{setError(asFile?'无法保存，请检查文件扩展名和目录权限。':'无法访问剪贴板，可以选中报告手动复制。')}
    finally{setBusy(false)}
  }
  return <Modal title={other?'导出双记录对照报告':item.report.example?'导出示例报告':'导出诊断报告'} onClose={close} wide>
    <div className="modal-content">
      <div className="share-bar">
        <div className="segmented small" role="group" aria-label="报告格式">
          <button aria-pressed={format==='md'} onClick={()=>setFormat('md')}>Markdown</button>
          <button aria-pressed={format==='json'} onClick={()=>setFormat('json')}>JSON</button>
        </div>
        {other&&<label className="check-label"><input type="checkbox" checked={english} onChange={e=>setEnglish(e.target.checked)}/>English comparison / 英文对照</label>}
        <label className="check-label"><input type="checkbox" checked={reveal} onChange={e=>setReveal(e.target.checked)}/>包含目标地址</label>
      </div>
      <pre tabIndex={0} className="report-preview" aria-label="报告预览">{text||(!error&&<Spinner/>)}</pre>
      {other&&english&&format==='json'&&<p className="subtle">Comparison labels are translated; the original records retain their original wording.</p>}
      <p className="privacy-note"><ShieldCheck size={17}/>{reveal?'报告会显示目标域名或 IP 和端口，请在分享前检查。':'已隐藏目标地址。不会包含代理地址、证书路径、账号或密钥。'}</p>
      {error&&<p className="error" role="alert">{error}</p>}
    </div>
    <footer>
      <button className="secondary" disabled={!text||busy} onClick={()=>doExport(true)}><Download size={16}/>保存文件</button>
      <button className="primary" disabled={!text||busy} onClick={()=>doExport(false)}>{copied?<Check size={16}/>:<Copy size={16}/>}{copied?'已复制':'复制报告'}</button>
    </footer>
  </Modal>
}

export function StepHelp({close}: {close:()=>void}) {
  return <Modal title="如何读懂结果" onClose={close}>
    <div className="modal-content">
      <p>从左到右看第一处失败。大部分情况下，从这一步开始排查最有用。</p>
      <dl className="terms">{(Object.keys(names) as StageKey[]).map(k=><div key={k}><dt>{names[k]}</dt><dd>{meaning[k]}</dd></div>)}</dl>
      <p className="privacy-note"><CircleHelp size={17}/>状态码来自匿名测试。收到 401、403 或 404，说明有 HTTP 响应，真实应用仍需单独确认。</p>
    </div>
    <footer><button className="primary" onClick={close}>知道了</button></footer>
  </Modal>
}
