import { useEffect, useId, useRef } from 'react'
import type { ReactNode } from 'react'
import { Check, Globe2, X } from 'lucide-react'
import codex from '@lobehub/icons-static-svg/icons/codex-color.svg'
import claude from '@lobehub/icons-static-svg/icons/claude-color.svg'
import type { AppID } from './types'

export function AppMark({ app }: { app: AppID }) {
  if (app === 'custom') return <Globe2 aria-hidden className="app-mark custom-icon" size={28} strokeWidth={1.7}/>
  if (app === 'git') return <svg aria-hidden className="app-mark git-icon" viewBox="0 0 32 32">
    <rect x="4.6" y="4.6" width="22.8" height="22.8" rx="2.55" transform="rotate(45 16 16)" fill="#f05033"/>
    <path d="m10 5 12 12m-6.5-6.5V23" stroke="white" fill="none" strokeWidth="2.2"/>
    <g fill="white"><circle cx="15.5" cy="10.5" r="2.55"/><circle cx="15.5" cy="22.7" r="2.55"/><circle cx="22.5" cy="17.5" r="2.55"/></g>
  </svg>
  return <img alt="" className={'app-mark '+app+'-icon'} src={app === 'codex' ? codex : claude} draggable="false"/>
}

export function Modal({ title, children, onClose, wide = false }: {
  title: string; children: ReactNode; onClose: () => void; wide?: boolean
}) {
  const id = useId()
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const dialog = ref.current!
    dialog.showModal()
    const active = dialog.querySelector<HTMLElement>('[data-focus]')
    if (active) active.focus()
    return () => { dialog.close() }
  }, [])
  return <dialog ref={ref} aria-labelledby={id} className={wide?'modal wide':'modal'}
    onCancel={event => { event.preventDefault(); onClose() }}
    onClick={event => { if (event.target === ref.current) onClose() }}>
    <div className="modal-inner">
      <header><h2 id={id}>{title}</h2>
        <button type="button" aria-label="关闭" className="icon-button" onClick={onClose}><X size={19}/></button>
      </header>
      {children}
    </div>
  </dialog>
}

export function Switch({ label, value, change, disabled }: {
  label: string; value: boolean; change: (on: boolean) => void; disabled?: boolean
}) {
  return <button type="button" role="switch" aria-label={label} aria-checked={value}
    className="switch" onClick={() => change(!value)} disabled={disabled}><span/></button>
}

export function Selected() {
  return <span className="selected" aria-hidden><Check size={11} strokeWidth={3.2}/></span>
}

export function Spinner() {
  return <span className="spinner" aria-hidden/>
}

export function Fallback({ message }: { message: string }) {
  return <main className="fallback">
    <img src="./mark.svg" width={48} height={48} alt=""/>
    <h1>NetTrace</h1>
    <p role="alert">{message}</p>
    <button className="primary" onClick={() => location.reload()}>重新加载</button>
  </main>
}
