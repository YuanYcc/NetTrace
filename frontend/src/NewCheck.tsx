import { useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import {
  Activity, ArrowRight, Check, ChevronDown, ChevronRight, CircleHelp, Globe2, Info as InfoIcon, Laptop, ListChecks,
  MonitorDot, PanelsTopLeft, SlidersHorizontal, TriangleAlert
} from 'lucide-react'
import type { AppID, Info, Input, LaunchContext, Policy, Settings } from './types'
import { browserLabels, envLabels, launchLabels, policyLabels } from './types'
import { AppMark, Modal, Selected, Switch } from './common'
import { Relay } from './Relay'
import { Plan } from './Plan'
import { preview } from './bridge'
import { parse } from './target'

export function makeInput(info: Info, settings: Settings): Input {
  return {app:'codex',target:info.apps[0].targets[0],browser:'unknown',distro:'',
    policy:settings.policy,timeout:settings.timeout,watch:settings.watch,wsPath:'',repoPath:'',launchContext:'unknown'}
}

function TargetField({ form, patch, info, error, onHelp }: {
  form: Input; patch: (updates: Partial<Input>) => void; info: Info; error: string; onHelp: () => void
}) {
  const options = info.apps.find(a => a.id === form.app)!.targets
  const [open, setOpen] = useState(false)
  const [trimmed, setTrimmed] = useState(false)
  const [active, setActive] = useState(0)
  const box = useRef<HTMLDivElement>(null)
  const input = useRef<HTMLInputElement>(null)
  // Keep the hint in the layout while editing. Adding a line on blur can
  // move the next control between pointerdown and click, losing that click.
  const trimHint=trimmed?'已移除路径和参数，只检查站点根地址。':
    parse(form.target)?.trimmed?'将移除路径和参数，只检查站点根地址。':''
  const update = (value: string, clean = false) => {
    const parsed = parse(value)
    setTrimmed(Boolean(clean && parsed?.trimmed))
    patch({ target:clean && parsed?.trimmed ? parsed.origin : value })
  }
  const select = (value: string) => {update(value);setOpen(false);input.current?.focus()}
  const openList = () => {
    setActive(Math.max(0,options.indexOf(form.target)))
    setOpen(true)
  }
  useEffect(() => {
    if (!open) return
    const click = (event: PointerEvent) => { if (!box.current?.contains(event.target as Node)) setOpen(false) }
    document.addEventListener('pointerdown',click)
    return () => document.removeEventListener('pointerdown',click)
  },[open])
  return <div className="target-field field" ref={box}>
    <div className="form-label">
      <label htmlFor="target">目标服务</label>
      <button className="hint" type="button" aria-label="如何填写目标服务" onClick={onHelp}><CircleHelp size={15}/></button>
    </div>
    <div className={'target-input' + (error?' invalid':'')}>
      <Globe2 size={18} aria-hidden/>
      <input id="target" aria-invalid={!!error} aria-describedby="target-tip" type="text" value={form.target}
        placeholder="输入域名或网站地址" autoCapitalize="none" spellCheck={false} autoComplete="off" ref={input}
        {...(options.length ? {role:'combobox', 'aria-autocomplete':'list' as const, 'aria-expanded':open, 'aria-controls':open?'targets':undefined, 'aria-activedescendant':open?'choice-'+active:undefined} : {})}
        onPaste={event => {
          const value = event.clipboardData.getData('text')
          if (parse(value)?.trimmed) {event.preventDefault();update(value,true);setOpen(false)}
        }}
        onKeyDown={event => {
          if (event.key==='Escape'||event.key==='Tab') setOpen(false)
          if (open && event.key==='Enter') { event.preventDefault();select(options[active]) }
          if (options.length && ['ArrowDown','ArrowUp'].includes(event.key)) {
            event.preventDefault()
            if (!open) openList()
            else setActive((active + (event.key==='ArrowDown'?1:-1) + options.length)%options.length)
          }
        }}
        onChange={event => { update(event.target.value);setOpen(false) }}
        onBlur={() => { if (parse(form.target)?.trimmed) update(form.target,true) }}/>
      {!!options.length && <button type="button" className="drop-toggle" aria-label="常用服务地址"
        aria-expanded={open} onClick={() => {input.current?.focus();if(open)setOpen(false);else openList()}}><ChevronDown size={17}/></button>}
    </div>
    {open && <div className="suggestions" role="listbox" id="targets" aria-label="常用服务">
      {options.map((s,i) => <div role="option" aria-selected={s===form.target} id={'choice-'+i}
        className={i===active?'highlighted':''} key={s} onMouseDown={e=>e.preventDefault()}
        onMouseEnter={()=>setActive(i)} onClick={()=>select(s)}>
        <span>{s}</span>{s===form.target && <Check size={15}/>}</div>)}
    </div>}
    <div id="target-tip" className={'target-tip '+(error?'error':'')} aria-live="polite">{error || trimHint}</div>
  </div>
}

export function PolicyFields({ value, patch, defaults }: {
  value: Pick<Settings,'timeout'|'policy'>; patch: (x: Partial<Settings>) => void; defaults?: boolean
}) {
  return <>
    <label className="setting-row">
      <span><strong>{defaults?'默认连接路径':'连接路径'}</strong>
        <small>{value.policy==='compare'?'分别尝试直连和适用的手动代理。':value.policy==='direct'?'跳过已配置的代理。':value.policy==='proxy'?'不直连目标；无适用代理时不发送请求。SOCKS5 仍可能在本机解析目标域名，SOCKS5H 由代理解析。':'也测试被 NO_PROXY 等规则排除的代理。'}</small>
      </span>
      <select value={value.policy} onChange={e=>patch({policy:e.target.value as Policy})}>
        {Object.entries(policyLabels).filter(([id])=>!defaults||id!=='all').map(([id,name])=><option key={id} value={id}>{name}</option>)}
      </select>
    </label>
    {value.policy==='all' && <p className="caution"><TriangleAlert size={16}/>代理会看见本应排除的目标。请先确认你有权这样做。</p>}
    <label className="setting-row">
      <span><strong>连接超时</strong><small>单次解析或请求允许的最长时间。</small></span>
      <select value={value.timeout} onChange={e=>patch({timeout:Number(e.target.value)})}>
        {[3,6,10,15,30].map(n=><option key={n} value={n}>{n} 秒</option>)}
      </select>
    </label>
  </>
}

function Advanced({ form, save, close }: {form:Input; save:(x:Partial<Input>)=>void; close:()=>void}) {
  const [draft,setDraft] = useState(form)
  const patch = (d:Partial<Input>)=>setDraft(prev=>({...prev,...d}))
  const valid = !draft.wsPath || (/^\/[a-zA-Z0-9._~!$&'()*+,=:@/-]{0,255}$/.test(draft.wsPath)&&!draft.wsPath.startsWith('//')&&!draft.wsPath.includes('..'))
  return <Modal title="诊断选项" onClose={close}>
    <div className="modal-content">
      <PolicyFields value={draft} patch={patch}/>
      <label className="setting-row">
        <span><strong>应用启动方式（自述）</strong><small>App launch context · 标注对照记录，不代表 NetTrace 在该应用内部运行。</small></span>
        <select value={draft.launchContext||'unknown'} onChange={e=>patch({launchContext:e.target.value as LaunchContext})}>
          {Object.entries(launchLabels).map(([id,label])=><option key={id} value={id}>{label}</option>)}
        </select>
      </label>
      {!!draft.watch && draft.app!=='custom' && <label className="setting-row">
        <span><strong>进程观测时长</strong><small>请在这段时间内回到应用重新连接。</small></span>
        <select value={draft.watch} onChange={e=>patch({watch:Number(e.target.value)})}>
          {[5,8,15,30,60].map(n=><option key={n} value={n}>{n} 秒</option>)}
        </select>
      </label>}
      <div className="stacked-field">
        <label htmlFor="socket">WebSocket 路径 <small>选填</small></label>
        <input id="socket" placeholder="例如 /socket" value={draft.wsPath} autoComplete="off"
          spellCheck={false} aria-invalid={!valid} onChange={e=>patch({wsPath:e.target.value.trim()})}/>
        {!valid ? <small className="error">使用以 / 开头的公开路径，不支持网址、参数或片段。</small>
          : <small>仅在知道实时连接入口时填写。此路径会发送给服务，请勿包含令牌或私人信息。留空则跳过。</small>}
      </div>
    </div>
    <footer><button className="secondary" onClick={close}>取消</button>
      <button className="primary" disabled={!valid} onClick={()=>{save(draft);close()}}>应用选项</button></footer>
  </Modal>
}

interface NewCheckProps {
  info: Info; form: Input; update: (d:Input) => void; run: (d: Input) => void
  defaultWatch: number; help: (topic:string)=>void; failure: string; dismiss: ()=>void
}

export function NewCheck({info,form,update,run,defaultWatch,help,failure,dismiss}: NewCheckProps) {
  const [advanced,setAdvanced] = useState(false)
  const [plan,setPlan] = useState(false)
  const [error,setError] = useState('')
  const patch = (vals: Partial<Input>) => {
    setError(''); dismiss()
    const changingTarget=vals.target!==undefined && vals.target!==form.target &&
      parse(vals.target)?.origin!==parse(form.target)?.origin
    // A browser answer, WS path and permission to ignore proxy exclusions apply
    // only to the service that was selected when those options were confirmed.
    const reset=changingTarget?{browser:'unknown' as const,wsPath:'',policy:form.policy==='all'?'compare' as const:form.policy}:{}
    update({...form,...vals,...reset})
  }
  const choose = (id:AppID) => {
    if(id===form.app)return
    const app=info.apps.find(a=>a.id===id)!
    patch({app:id,target:app.targets[0]||'',wsPath:'',browser:'unknown',repoPath:'',launchContext:'unknown'})
  }
  const start = (event: FormEvent) => {
    event.preventDefault()
    const service=parse(form.target)
    if(!service){
      setError('请填写有效域名或 HTTP(S) 地址，不能包含账号或密码。')
      document.getElementById('target')?.focus()
      return
    }
    const input={...form,target:service.origin,watch:form.app==='custom'?0:form.watch,repoPath:form.app==='git'?form.repoPath?.trim():undefined}
    if(service.trimmed)update({...form,target:service.origin})
    run(input)
  }
  const hasWSL=info.distros.length>0
  const local=envLabels[info.platform]||info.platform
  const watch=form.app!=='custom' && !!form.watch
  const activeOptions=form.policy!=='compare'||form.wsPath||form.timeout!==6||form.launchContext&&form.launchContext!=='unknown'
  const [repoPickError,setRepoPickError]=useState(false)
  const selectRepo=async()=>{
    setRepoPickError(false)
    try { const path=await window.go?.main?.Native.SelectRepo(); if(path)patch({repoPath:path}) }
    catch{setRepoPickError(true)}
  }
  return <>
    <form className="diagnostic-panel" onSubmit={start}>
      <div className="panel-intro">
        <Relay/>
        <div className="intro-content">
          <h2>哪个应用连不上？</h2>
          <button type="button" className="plan-button" onClick={()=>setPlan(true)}>
            <ListChecks size={17}/>预览诊断计划<ChevronRight size={14}/>
          </button>
        </div>
      </div>
      <div className="form-body">
        <div className="app-choices" role="group" aria-label="选择应用">
          {info.apps.map(a=><button type="button" className="app-choice" aria-pressed={form.app===a.id} key={a.id} onClick={()=>choose(a.id)}>
            <AppMark app={a.id}/><span>{a.name}</span>{form.app===a.id && <Selected/>}
          </button>)}
        </div>
        <div className="basic-fields">
          <TargetField key={form.app} form={form} patch={patch} info={info} error={error} onHelp={()=>help('target')}/>
          <div className="field">
            <div className="form-label" id="browser-label">浏览器能打开吗？</div>
            <div role="group" aria-labelledby="browser-label" className="segmented">
              {(['yes','no','unknown'] as const).map(b=><button type="button" key={b} aria-pressed={form.browser===b}
                onClick={()=>patch({browser:b})}>{browserLabels[b]}</button>)}
            </div>
          </div>
        </div>
        {form.app==='git'&&<div className="repo-field stacked-field">
          <label htmlFor="repo">Git 本地仓库目录 <small>选填 · Repository folder</small></label>
          <div className="repo-input"><input id="repo" value={form.repoPath||''} autoComplete="off" spellCheck={false}
            placeholder="本地绝对目录（Absolute path）" onChange={e=>patch({repoPath:e.target.value})}/>
            {window.go?.main?.Native&&<button type="button" className="secondary" onClick={selectRepo}>选择文件夹</button>}</div>
          {repoPickError&&<small role="alert" className="error">无法打开文件夹选择器，可以直接输入目录。</small>}
          <small>仅只读查询所选目录中的 Git 网络配置；未选择时使用 NetTrace 启动目录。目录不会写入报告或传给 WSL。</small>
        </div>}
        <div className="section-rule"/>
        <div className="options-section">
          <div className="option-row">
            <div className="option-icon"><Laptop size={21}/></div>
            <div className="option-info"><strong>诊断环境</strong><small>{form.distro?'同时检查 '+local+' 和所选的 WSL 2 发行版':hasWSL?local+' 本机，可同时对照 WSL 2':local+' 本机'}</small></div>
            <div className="row-controls">
              {form.distro && <select aria-label="WSL 2 发行版" value={form.distro} onChange={e=>patch({distro:e.target.value})}>
                {info.distros.map(d=><option key={d}>{d}</option>)}</select>}
              {hasWSL ? <><span>对照 WSL 2</span>
                <Switch value={!!form.distro} label="对照 WSL 2" change={v=>patch({distro:v?info.distros[0]:''})}/></> :
                <button type="button" className="text-button muted" onClick={()=>help('wsl')}>WSL 2 不可用<ChevronRight size={15}/></button>}
            </div>
          </div>
          <div className="option-row">
            <div className="option-icon"><MonitorDot size={21}/></div>
            <div className="option-info"><strong>观察应用连接</strong>
              <small>{form.app==='custom'?'自定义目标仅运行独立网络测试':watch?'看到提示后，请在 '+form.watch+' 秒内回到应用重试连接':'仅运行网络测试，不读取应用的连接状态'}</small></div>
            <div className="row-controls">
              <Switch value={watch} label="观察应用连接" disabled={form.app==='custom'} change={v=>patch({watch:v?defaultWatch||8:0})}/>
            </div>
          </div>
        </div>
        {form.distro && <p className="inline-info"><PanelsTopLeft size={15}/>开始时会启动所选发行版，并在其中运行临时助手。</p>}
        {form.policy==='all' && <p className="caution"><TriangleAlert size={16}/>本次也会通过被例外规则排除的代理访问目标。</p>}
        {failure && <p className="error inline-info" role="alert"><InfoIcon size={16}/>{failure}</p>}
      </div>
      <div className="action-row">
        <button className={'options-button'+(activeOptions?' changed':'')} type="button" onClick={()=>setAdvanced(true)}>
          <SlidersHorizontal size={17}/>诊断选项{activeOptions&&<span className="option-dot"/>}
        </button>
        <div className="launch">
          <span className="path-label visually-hidden">{form.wsPath?'含 WebSocket · ':''}{policyLabels[form.policy]}</span>
          <label className="route-picker"><span>本次连接路径</span><select aria-label="本次连接路径" value={form.policy} onChange={e=>patch({policy:e.target.value as Policy})}>
            {Object.entries(policyLabels).filter(([id])=>id!=='all'||form.policy==='all').map(([id,name])=><option key={id} value={id}>{name}</option>)}
          </select>{form.policy==='proxy'&&<small>不直连目标；SOCKS5 可能本机解析 DNS。</small>}</label>
          <button type="submit" className="primary launch-button"><Activity size={19}/>{preview?'体验示例诊断':'开始诊断'}<ArrowRight size={17}/></button>
        </div>
      </div>
    </form>
    {plan&&<Plan form={form} info={info} close={()=>setPlan(false)} options={()=>{setPlan(false);setAdvanced(true)}}/>}
    {advanced && <Advanced form={form} save={patch} close={()=>setAdvanced(false)}/>}
  </>
}
