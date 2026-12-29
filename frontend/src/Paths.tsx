import { useState } from 'react'
import { ArrowUpRight, ChartNoAxesColumn, CircleAlert, CircleCheck, CircleMinus, CircleX, Route as RouteIcon } from 'lucide-react'
import type { Environment, Report, Route, Stage, StageKey } from './types'
import { envLabels, routeLabels, environmentErrorLabels } from './types'

type Field = StageKey | 'targetDNS'
type Point = {env:string; route:Route; field:Field; stage:Stage}

export const names: Record<Field,string> = {
  dns:'DNS', targetDNS:'目标 DNS', tcp:'TCP', proxy:'代理', tls:'TLS', http:'HTTP', ws:'WebSocket',
}
export const meaning: Record<Field,string> = {
  dns:'解析本次连接的服务器地址', targetDNS:'区分 SOCKS 代理自身与目标服务的域名解析',
  tcp:'建立到远端的连接', proxy:'检查代理转发或通道', tls:'验证到目标的加密连接与证书',
  http:'匿名请求网站根路径', ws:'用单独的连接检查升级握手',
}
export const stateText = {ok:'通过', fail:'失败', skip:'未验证', notice:'有响应'}
const stateIcon = {ok:CircleCheck, fail:CircleX, skip:CircleMinus, notice:CircleAlert}

function explain(report:Report, point:Point) {
  const {env,route,field,stage}=point
  const match=report.findings.find(f=>f.code===stage.code&&f.environment===env&&f.route===route.name)
  if(match)return match.detail
  if(stage.code==='ip_literal')return '地址已经是 IP，无需进行域名解析。'
  if(stage.code==='dns_via_proxy')return 'SOCKS5H 由代理解析目标域名。本机没有单独验证这一步，也不能据此判断代理是否已完成解析。'
  if(field==='ws'&&!report.wsRequested)return '本轮没有指定 WebSocket 路径，因此未发起握手。'
  if(stage.state==='skip')return '本轮未验证这一步。请结合前面的步骤判断，不能据此推断连接成功或失败。'
  const endpoint=route.name==='direct'?'目标服务':'代理服务器'
  switch(field){
    case 'dns': return '解析的是'+endpoint+'的地址。域名解析成功仍需结合 TCP 状态判断能否连接。'
    case 'targetDNS': return 'SOCKS5 在本机解析目标域名，探针仅使用第一个返回的地址尝试建立通道。'
    case 'tcp': return '这里记录与'+endpoint+'建立 TCP 连接的结果。应用进程的连接状态另见下方观测。'
    case 'proxy': return '这一步只反映代理转发或通道状态。目标站点的响应见 HTTP 列。'
    case 'tls': return '独立探针使用本机信任库验证目标证书，应用可能使用其他证书配置。'
    case 'http': return '探针匿名发送 HEAD /，不跟随跳转。收到 HTTP 响应不能证明应用已登录或可访问具体接口。'
    case 'ws': return '探针另建连接检查 WebSocket 握手，不发送登录信息，也不验证后续消息。'
  }
}

function status(point:Point){
  const {field,stage}=point
  if(stage.code==='ip_literal')return '无需解析'
  if(stage.code==='dns_via_proxy')return '由代理解析'
  if(stage.http&&(field==='http'||field==='ws'||stage.state==='fail'))return String(stage.http)
  return stateText[stage.state]
}

function location(point:Point) {
  return [envLabels[point.env],routeLabels[point.route.name],names[point.field]].join(' · ')
}

function Measurement({point,active,select,maximum,timing}:{
  point:Point;active:boolean;select:()=>void;maximum:number;timing:boolean
}) {
  const {stage}=point
  const Icon=stateIcon[stage.state]
  const duration=stage.ms?stage.ms+' ms':''
  const label=[location(point),stateText[stage.state],status(point),duration].filter((value,i,all)=>value&&all.indexOf(value)===i).join(' · ')
  return <button type="button" className={'stage '+stage.state+(timing&&stage.state!=='skip'?' timed':'')} aria-label={label}
    aria-pressed={active} title={label} onClick={select}>
    {timing&&stage.state!=='skip'?<>
      <Icon size={13} aria-hidden/>{duration||'未记录'}
      {!!stage.ms&&<span className="timing-track" aria-hidden>
        <span className="timing-bar" style={{width:stage.ms/maximum*100+'%'}}/>
      </span>}
    </>:<><Icon size={14} aria-hidden/>{status(point)}</>}
  </button>
}

function Detail({report,point,guide}:{report:Report;point:Point;guide:(id:string)=>void}) {
  const {stage,field}=point
  const Icon=stateIcon[stage.state]
  const topic=field==='targetDNS'?'dns':stage.code?.startsWith('proxy_')?'proxy':field
  return <div className={'stage-detail '+stage.state}>
    <div aria-live="polite" aria-atomic="true">
      <div className="stage-heading">
        <Icon size={17} aria-hidden/>
        <strong>{location(point)}</strong>
        <span>{stateText[stage.state]}{stage.http?' · '+stage.http:''}{stage.ms?' · '+stage.ms+' ms':''}</span>
        {stage.code&&<code>{stage.code}</code>}
      </div>
      <p>{explain(report,point)}</p>
    </div>
    <button className="text-button" onClick={()=>guide(topic)}>查看攻略<ArrowUpRight size={14}/></button>
  </div>
}

export function Paths({report,guide}:{report:Report;guide:(id:string)=>void}) {
  const [selection,setSelection]=useState<Point>()
  const [timing,setTiming]=useState(false)
  const paths=report.environments.flatMap(e=>e.error?[]:e.routes??[])
  const fields=(Object.keys(names) as Field[]).filter(k=>k!=='targetDNS'||paths.some(p=>p.targetDNS))
  const rows=report.environments.flatMap<{env:Environment;route?:Route;points:Point[]}>(env=>{
    const routes=env.error?[]:env.routes??[]
    if(!routes.length)return [{env,points:[]}]
    return routes.map(route=>{
      const points=fields.flatMap(field=>{
        const stage=route[field]
        if(!stage||field==='proxy'&&route.name==='direct'||field==='tls'&&report.scheme==='http')return []
        return [{env:env.kind,route,field,stage}]
      })
      return {env,route,points}
    })
  })
  const points=rows.flatMap(row=>row.points)
  const maximum=Math.max(0,...points.map(p=>p.stage.ms||0))
  const selected=selection||points.find(p=>p.stage.state==='fail')||points.find(p=>p.stage.state==='notice')
    ||points.find(p=>p.field==='http'&&p.stage.state==='ok')||points[0]
  return <section className="card results-panel paths">
    <div className="card-title">
      <h2><RouteIcon size={18}/>连接路径对照<small>独立探针</small></h2>
      {paths.length>0&&<div className="segmented path-mode" role="group" aria-label="连接路径视图">
        <button aria-pressed={!timing} onClick={()=>setTiming(false)}>状态</button>
        <button aria-pressed={timing} onClick={()=>setTiming(true)}><ChartNoAxesColumn size={15}/>耗时</button>
      </div>}
    </div>
    <div className="table-wrap" tabIndex={0} role="region" aria-label="连接步骤对照表">
      <table>
        <thead><tr><th scope="col">环境与路径</th>{fields.map(k=><th scope="col" title={meaning[k]} key={k}>{names[k]}</th>)}</tr></thead>
        <tbody>{rows.map(({env,route,points})=>route?
          <tr key={env.kind+route.name}>
            <th scope="row">{envLabels[env.kind]} <span>· {routeLabels[route.name]}{route.bypassed?'（例外）':''}</span></th>
            {fields.map(field=>{
              const point=points.find(p=>p.field===field)
              return <td key={field}>{point?<Measurement point={point} maximum={maximum} timing={timing}
                select={()=>setSelection(point)} active={point.route===selected.route&&field===selected.field}/>
                :<span className="na" title="不适用">—</span>}</td>
            })}
          </tr>:
          <tr key={env.kind}><th scope="row">{envLabels[env.kind]}</th>
            <td colSpan={fields.length}>{environmentErrorLabels[env.error||'']||'未取得该环境的诊断结果'}</td></tr>
        )}</tbody>
      </table>
    </div>
    {selected&&<Detail point={selected} report={report} guide={guide}/>}
    <p className="table-note">{selected&&'点选步骤查看说明。'}代理行的 DNS 和 TCP 指向代理。
      {timing&&'条长按最长耗时缩放。未记录或不足 1 ms 时无条形，各步骤耗时不可直接相加。'}</p>
  </section>
}
