import { Globe2, Laptop, MonitorDot, Network, ShieldCheck, TriangleAlert } from 'lucide-react'
import type { Info, Input, Policy } from './types'
import { envLabels, launchLabels, policyLabels } from './types'
import { Modal } from './common'
import { parse } from './target'
import { preview } from './bridge'

const policyDetails:Record<Policy,string>={
  direct:'仅尝试直连目标服务，跳过代理。',
  proxy:'只尝试适用代理，没有适用代理时不发送目标请求。SOCKS5 仍可能在本机解析目标域名。',
  compare:'分别尝试直连和适用的手动代理，遵循代理例外规则。',
  all:'尝试直连和全部代理。命中例外规则的目标也会发送给代理，请先确认已获授权。',
}

// The preview must not call the engine or print unvalidated input, WebSocket
// paths, repository directories or distribution names.
export function Plan({info,form,close,options}:{
  info:Info;form:Input;close:()=>void;options:()=>void
}){
  const app=info.apps.find(a=>a.id===form.app)!.name
  const target=parse(form.target)?.origin
  const watch=form.app!=='custom'&&form.watch
  return <Modal title="本次诊断计划" onClose={close}>
    <div className="modal-content">
      <p className="plan-note"><ShieldCheck size={17}/>{preview?'网页预览使用模拟数据，不会访问输入的地址。':'预览仅核对选项。点击「开始诊断」后才会连接。'}</p>
      <div className="help-list plan-list">
        <div><span className="option-icon"><Globe2 size={20}/></span>
          <div><h3>{app} · {target||'请先填写有效的目标地址'}</h3>
            <p>匿名发送 HEAD /，不跟随跳转。{form.wsPath?'收到适用的 HTTP 响应后，将另建连接向所填路径发送 WebSocket 握手。':'未选择 WebSocket 握手。'}</p>
            {target?.startsWith('http:')&&<p className="plan-warning">目标使用明文 HTTP。</p>}
          </div>
        </div>
        <div><span className="option-icon"><Network size={20}/></span>
          <div><h3>{policyLabels[form.policy]} · 单次超时 {form.timeout} 秒</h3>
            <p className={form.policy==='all'?'plan-warning':''}>{policyDetails[form.policy]}</p>
          </div>
        </div>
        <div><span className="option-icon"><Laptop size={20}/></span>
          <div><h3>{envLabels[info.platform]||info.platform}{form.distro?' + WSL 2':' 本机'}</h3>
            <p>只读检查网络配置。{form.distro?'将启动所选发行版，在其中运行临时助手。':'不启动 WSL 助手。'}</p>
            {form.app==='git'&&<p>{form.repoPath?.trim()?'本机从所选仓库查询 Git 配置，不保存目录。':'从 NetTrace 启动目录查询 Git 配置。'}</p>}
          </div>
        </div>
        <div><span className="option-icon"><MonitorDot size={20}/></span>
          <div><h3>{watch?'观测应用连接 '+watch+' 秒':'不观测应用连接'}</h3>
            <p>{watch?'看到提示后切回 '+app+' 重试一次。只匹配同一用户的进程与远端连接。':'仅运行独立探针和只读配置检查。'}</p>
            {form.launchContext&&form.launchContext!=='unknown'&&<p>启动方式（自述） · {launchLabels[form.launchContext]}</p>}
          </div>
        </div>
      </div>
      {form.wsPath&&<p className="caution"><TriangleAlert size={16}/>握手路径会发给服务，请勿填写令牌或私人信息。</p>}
    </div>
    <footer>
      <button className="secondary" onClick={options}>调整选项</button>
      <button className="primary" onClick={close}>返回诊断页</button>
    </footer>
  </Modal>
}
