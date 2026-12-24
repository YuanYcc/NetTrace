import { useEffect,useState } from 'react'
import { ArrowRight, ChevronDown, Columns2, FileText, Repeat2 } from 'lucide-react'
import { AppMark, Modal, Spinner } from './common'
import type { AppID, Comparison, Info, Item, Report } from './types'
import { launchLabels } from './types'
import { api } from './bridge'

export function Compare({current,items,info,choose,exportPair}:{
  current:Item;items:Item[];info:Info;choose:(app:AppID)=>void;exportPair:(item:Item)=>void
}) {
  const [show,setShow]=useState(false)
  const [picking,setPicking]=useState(false)
  const [otherID,setOtherID]=useState('')
  const [comparison,setComparison]=useState<Comparison>()
  const [error,setError]=useState(false)
  const appName=(id:AppID)=>info.apps.find(a=>a.id===id)!.name
  const r=current.report
  const others=items.filter(i=>i.id!==current.id&&!i.report.example&&i.report.target===r.target)
  const other=others.find(i=>i.id===otherID)||others[0]
  // Both UI and exports use the same backend comparisons, not a simplified
  // aggregate of route successes/failures or different HTTP timings.
  useEffect(()=>{
    let live=true
    setComparison(undefined);setError(false)
    if(!r.example&&other)api.Compare(current.id,other.id)
      .then(v=>{if(live)setComparison(v)})
      .catch(()=>{if(live)setError(true)})
    return ()=>{live=false}
  },[current.id,other?.id,r.example])
  if(r.example||!r.target)return null
  const changed=comparison?.rows.filter(row=>row.different)||[]
  const ordered=[...changed,...(comparison?.rows.filter(row=>!row.different)||[])]
  const label=(report:Report)=>appName(report.app)+' · '+launchLabels[report.launchContext||'unknown']+' · '+new Date(report.created).toLocaleTimeString('zh-CN',{hour12:false})
  return <>
    <section className="card comparison">
      <div className="compare-top">
        {other?<button type="button" className="compare-open" aria-expanded={show} onClick={()=>setShow(!show)}>
          <Columns2 size={18}/><span>同一服务对照</span><small>{error?'对照不可用':!comparison?'读取中…':changed.length ? changed.length+' 项记录不同':'所列记录一致'}</small>
          <ChevronDown size={16}/></button>:
          <div className="compare-open"><Columns2 size={18}/><span>同一服务对照</span><small>再测一个应用，或同一应用的不同启动方式</small></div>}
        <button type="button" className="text-button" onClick={()=>setPicking(true)}><Repeat2 size={15}/>换应用对照</button>
      </div>
      {show&&other&&<div className="comparison-content">
        <label>选择要对照的记录
          <select value={other.id} onChange={e=>setOtherID(e.target.value)}>
            {others.map(i=><option key={i.id} value={i.id}>{label(i.report)}</option>)}
          </select>
        </label>
        {error?<p className="compare-summary error" role="alert">无法读取这两份记录，请重新选择。</p>:!comparison?<p className="compare-summary" role="status"><Spinner/>正在读取对照记录</p>:<>
          <div className="compare-summary">
            <strong>{comparison.firstProbeDifference?'第一处可配对的探针差异：'+comparison.firstProbeDifference:'未发现可配对的探针差异；未测试的路径不视为相同。'}</strong>
            <p>{comparison.nextCheck}</p>
          </div>
          <div className="table-wrap" role="region" tabIndex={0} aria-label="两次记录差异">
            <table>
              <thead><tr><th scope="col">项目</th><th scope="col">A · {label(r)}</th><th scope="col">B · {label(other.report)}</th></tr></thead>
              <tbody>{ordered.map(row=><tr key={row.key} className={row.different?'different':''}>
                <th scope="row">{row.label}{row.different&&<small>不同</small>}</th>
                <td>{row.a}</td><td>{row.b}</td></tr>)}</tbody>
            </table>
          </div>
          <div className="compare-summary">
            <button type="button" className="secondary" onClick={()=>exportPair(other)}><FileText size={16}/>导出双记录对照</button>
          </div>
        </>}
        <p className="table-note">仅比较同一地址的独立记录。启动方式为自述；时间、WSL 发行版和握手路径可能不同。不能证明实际应用请求成功或差异原因。单次导出仍仅包含当前记录。</p>
      </div>}
    </section>
    {picking&&<Modal title="用哪个应用对照？" onClose={()=>setPicking(false)}>
      <div className="modal-content">
        <p>将保留目标地址和浏览器反馈。请在下一页确认诊断选项（含自述启动方式）后再开始。同一应用也可再次对照。</p>
        <p className="comparison-origin">{r.target}</p>
        <div className="compare-apps">{info.apps.map(a=>
          <button className="secondary" key={a.id} onClick={()=>{setPicking(false);choose(a.id)}}>
            <AppMark app={a.id}/>{a.name}{a.id===r.app?'（再次）':''}<ArrowRight size={16}/>
          </button>)}</div>
      </div>
    </Modal>}
  </>
}
