import { ArrowRight, ChevronRight, CirclePlay, Clock3, Columns2, History as HistoryIcon, Search, X } from 'lucide-react'
import { AppMark } from './common'
import type { Info, Item } from './types'
import { envLabels, launchLabels, launchSummary, policyLabels } from './types'

const filters={all:'全部',attention:'警告和错误',paired:'可对照'}
export interface HistoryFilter { query:string; scope:keyof typeof filters }
export const initialFilter:HistoryFilter={query:'',scope:'all'}

function canCompare(item:Item,items:Item[]){
  return !!item.report.target&&!item.report.example&&
    items.some(other=>other.id!==item.id&&!other.report.example&&other.report.target===item.report.target)
}

function matches(item:Item,items:Item[],info:Info,filter:HistoryFilter){
  const r=item.report
  if(filter.scope==='paired'&&!canCompare(item,items))return false
  if(filter.scope==='attention'&&!r.findings.some(f=>f.level==='error'||f.level==='warning'))return false
  const query=filter.query.trim().toLowerCase()
  if(!query)return true
  const terms=[info.apps.find(a=>a.id===r.app)!.name,r.target,policyLabels[r.policy],launchLabels[r.launchContext||'unknown'],
    ...r.environments.map(e=>envLabels[e.kind]||e.kind),
    ...r.findings.flatMap(f=>[f.title,f.code])]
  return terms.some(term=>term.toLowerCase().includes(query))
}

export function History({items,select,back,example,info,filter,update}:{
  items:Item[];select:(i:Item,compare?:boolean)=>void;back:()=>void;example:()=>void;info:Info
  filter:HistoryFilter;update:(filter:HistoryFilter)=>void
}) {
  const visible=items.filter(item=>matches(item,items,info,filter))
  return <>
    {items.length===0?
      <div className="empty card">
        <span className="empty-symbol"><HistoryIcon size={42} strokeWidth={1.6}/></span>
        <h2>还没有诊断记录</h2>
        <p>完成一次诊断后，可以在这里重新查看或导出报告。</p>
        <div><button className="secondary" onClick={example}><CirclePlay size={16}/>查看示例</button>
          <button className="primary" onClick={back}>去诊断<ArrowRight size={16}/></button></div>
      </div>:<>
      <div className="history-tools">
        <div className="search-field">
          <Search size={18}/>
          <input type="search" autoComplete="off" spellCheck={false} aria-label="搜索本次会话"
            placeholder="搜索应用、目标、启动方式或线索代码" value={filter.query} onChange={e=>update({...filter,query:e.target.value})}/>
          {filter.query&&<button aria-label="清除搜索" className="icon-button" onClick={()=>update({...filter,query:''})}><X size={17}/></button>}
        </div>
        <div className="segmented" role="group" aria-label="筛选诊断记录">
          {(Object.keys(filters) as HistoryFilter['scope'][]).map(scope=>
            <button key={scope} aria-pressed={scope===filter.scope} onClick={()=>update({...filter,scope})}>{filters[scope]}</button>)}
        </div>
      </div>
      <div className="history-stats">
        <strong role="status">显示 {visible.length} / {items.length} 条记录</strong>
        <small>同一服务有多条记录时，可以直接对照</small>
      </div>
      {visible.length===0?
        <div className="empty card"><Search size={36}/><h2>没有匹配的诊断记录</h2>
          <button className="secondary" onClick={()=>update(initialFilter)}>重置筛选</button>
        </div>:
        <div className="card history-list">{visible.map(item=>{
          const r=item.report
          const finding=r.findings[0]
          const app=info.apps.find(a=>a.id===r.app)!.name
          const time=new Date(r.created).toLocaleTimeString('zh-CN',{hour12:false})
          const launch=launchSummary(r.launchContext)
          return <div className="history-item" key={item.id}>
            <button className="history-row" onClick={()=>select(item)}>
              <AppMark app={r.app}/>
              <span className="history-meta"><strong>{app}</strong><small title={r.target}>{r.target}</small></span>
              <span className="history-meta">
                <span className={'history-finding '+finding.level}><span/>{finding.title}</span>
                <small>{r.launchContext&&r.launchContext!=='unknown'?launch+' · ':''}{policyLabels[r.policy]} · {r.environments.map(e=>envLabels[e.kind]).join(' + ')}</small>
              </span>
              <time dateTime={r.created}>{time}</time>
              <ChevronRight size={17}/>
            </button>
            {canCompare(item,items)&&<button className="text-button history-compare" aria-label={'对照 '+app+' '+time}
              onClick={()=>select(item,true)}><Columns2 size={15}/>对照</button>}
          </div>
        })}</div>}
    </>}
    <div className="muted-note"><Clock3 size={15}/>本次会话仅保留最近 12 次诊断，退出后自动清空。需要保留时请先导出。</div>
  </>
}
