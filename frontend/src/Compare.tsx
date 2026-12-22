import { useState } from 'react'
import { ArrowRight, ChevronDown, Columns2, Repeat2 } from 'lucide-react'
import { AppMark, Modal } from './common'
import type { AppID, Info, Item, Report, Route } from './types'
import { browserLabels, envLabels, policyLabels, routeLabels } from './types'

const observed: Record<string,string> = {
  disabled:'未开启',not_running:'未发现进程',no_match:'未匹配到连接',
  unavailable:'无法观测',cancelled:'已停止',observed:'匹配到连接'
}
const stages = {dns:'DNS',tcp:'TCP',proxy:'代理',tls:'TLS',http:'HTTP'}
const state = {ok:'通过',skip:'未验证',fail:'失败',notice:'有响应'}
const certificates: Record<string,string> = {missing:'不可用',unchecked:'未检查',set:'已指定'}
const tcp:Record<string,string> = {established:'已建立',connecting:'连接中',other:'其他状态'}

function summarize(r:Route) {
  for (const key of Object.keys(stages) as (keyof typeof stages)[]) {
    const s = r[key]
    if(s.state==='fail') return stages[key]+' 失败'+(s.http?' '+s.http:'')
  }
  return r.http.http?'HTTP '+r.http.http:'未收到响应'
}

// Differences concern recorded facts, never latency fluctuations or inferred application success.
function facts(r:Report) {
  const rows = new Map<string,string>()
  rows.set('浏览器反馈', browserLabels[r.browser])
  rows.set('所选路径',policyLabels[r.policy])
  for(const e of r.environments) {
    const prefix=envLabels[e.kind]+' · '
    if(e.error){rows.set(prefix+'环境',e.error==='no_proxy'?'无适用代理':'未取得结果');continue}
    rows.set(prefix+'配置的代理',e.config.proxies?.map(p=>routeLabels[p]).join('、')||'未检测到')
    if(e.config.bypassed?.length)rows.set(prefix+'代理例外',e.config.bypassed.map(p=>routeLabels[p]).join('、'))
    for(const c of e.config.certs||[])rows.set(prefix+c.source,certificates[c.state])
    for(const route of e.routes||[]) {
      const label=prefix+routeLabels[route.name]
      rows.set(label,summarize(route))
      if(r.wsRequested)rows.set(label+' WS',[state[route.ws.state],route.ws.http].filter(Boolean).join(' '))
    }
    const o=e.observed
    const matching=o.matches?.map(m=>(m.scope==='proxy'?'代理':'目标')+' TCP '+tcp[m.state]).join('、')
    rows.set(prefix+'进程观测',(matching||observed[o.state])+(o.partial?'（不完整）':''))
  }
  return rows
}

export function Compare({current,items,info,choose}:{
  current:Item;items:Item[];info:Info;choose:(app:AppID)=>void
}) {
  const [show,setShow]=useState(false)
  const [picking,setPicking]=useState(false)
  const [otherID,setOtherID]=useState('')
  const appName=(id:AppID)=>info.apps.find(a=>a.id===id)!.name
  const r=current.report
  if(r.example||!r.target)return null
  const others=items.filter(i=>i.id!==current.id&&!i.report.example&&i.report.target===r.target)
  const other=others.find(i=>i.id===otherID)||others[0]
  const left=facts(r)
  const right=other?facts(other.report):new Map<string,string>()
  const rows=Array.from(new Set([...left.keys(),...right.keys()]))
  const changed=rows.filter(k=>left.get(k)!==right.get(k))
  const ordered=changed.concat(rows.filter(k=>!changed.includes(k)))
  const label=(report:Report)=>appName(report.app)+' · '+new Date(report.created).toLocaleTimeString('zh-CN',{hour12:false})
  return <>
    <section className="card comparison">
      <div className="compare-top">
        {other?<button type="button" className="compare-open" aria-expanded={show} onClick={()=>setShow(!show)}>
          <Columns2 size={18}/><span>同一服务对照</span><small>{changed.length ? changed.length+' 项记录不同':'所列记录一致'}</small>
          <ChevronDown size={16}/></button>:
          <div className="compare-open"><Columns2 size={18}/><span>同一服务对照</span><small>再测一个应用，查看两次的差异</small></div>}
        <button type="button" className="text-button" onClick={()=>setPicking(true)}><Repeat2 size={15}/>换应用对照</button>
      </div>
      {show&&other&&<div className="comparison-content">
        <label>选择要对照的记录
          <select value={other.id} onChange={e=>setOtherID(e.target.value)}>
            {others.map(i=><option key={i.id} value={i.id}>{label(i.report)}</option>)}
          </select>
        </label>
        <div className="table-wrap" role="region" tabIndex={0} aria-label="两次记录差异">
          <table>
            <thead><tr><th scope="col">项目</th><th scope="col">{label(r)}</th><th scope="col">{label(other.report)}</th></tr></thead>
            <tbody>{ordered.map(k=><tr key={k} className={changed.includes(k)?'different':''}>
              <th scope="row">{k}{changed.includes(k)&&<small>不同</small>}</th>
              <td>{left.get(k)||'无记录'}</td><td>{right.get(k)||'无记录'}</td></tr>)}</tbody>
          </table>
        </div>
        <p className="table-note">仅比较同一地址的检查记录。启动方式、时间、WSL 发行版和握手路径可能不同。导出报告只包含当前选中的一次诊断。</p>
      </div>}
    </section>
    {picking&&<Modal title="用哪个应用对照？" onClose={()=>setPicking(false)}>
      <div className="modal-content">
        <p>将保留目标地址和浏览器反馈。请在下一页确认诊断选项后再开始。</p>
        <p className="comparison-origin">{r.target}</p>
        <div className="compare-apps">{info.apps.filter(a=>a.id!==r.app).map(a=>
          <button className="secondary" key={a.id} onClick={()=>{setPicking(false);choose(a.id)}}>
            <AppMark app={a.id}/>{a.name}<ArrowRight size={16}/>
          </button>)}</div>
      </div>
    </Modal>}
  </>
}
