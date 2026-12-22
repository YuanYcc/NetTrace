import type { Article } from './types'

export function parse(value: string) {
  const raw = value.trim()
  if (!raw || /[\s\\]/.test(raw) || raw.length > 2048) return
  try {
    const input = /^[a-z][a-z0-9+.-]*:\/\//i.test(raw) ? raw : 'https://' + raw
    const authority = input.slice(input.indexOf('://')+3).split(/[/?#]/,1)[0]
    if(!authority || /[@%]/.test(authority) || authority.endsWith(':'))return
    const url = new URL(input)
    if (!['https:', 'http:'].includes(url.protocol) || !url.hostname || url.username || url.password || url.port === '0') return
    const hostname=url.hostname.replace(/\.$/,'')
    // The browser accepts IPv4 shorthands like 127.1, hexadecimal and octal.
    // Reject implicit rewrites so the origin always matches the user's choice.
    if(/^[0-9.]+$/.test(hostname) && hostname!==authority.split(':')[0].replace(/\.$/,''))return
    if(!hostname.startsWith('[') && (hostname.length>253 || hostname.split('.').some(x=>!x || x.length>63 || !/^[a-z0-9-]+$/i.test(x) || x.startsWith('-') || x.endsWith('-'))))return
    url.hostname=hostname
    const rest=input.slice(input.indexOf('://')+3+authority.length)
    return {origin:url.origin,hostname,trimmed:!!rest && rest!=='/'}
  } catch { return }
}

export function appliesToSite(a:Article, host?:string) {
  return !!host && a.sites?.some(site => host===site || host.endsWith('.'+site))
}
