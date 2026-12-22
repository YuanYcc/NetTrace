// The illustration is made of independent vector shapes. No network resources.
export function Relay() {
  return <svg className="relay" viewBox="0 0 390 154" fill="none" aria-hidden="true" focusable="false">
    <defs>
      <linearGradient id="panel" x1="0" y1="0" x2=".82" y2="1">
        <stop stopColor="#fff"/><stop offset="1" stopColor="#e1edff"/>
      </linearGradient>
      <linearGradient id="screen" x1=".2" y1=".15" x2=".82" y2=".92">
        <stop stopColor="#96c1ff"/><stop offset=".48" stopColor="#548aff"/><stop offset="1" stopColor="#3362ed"/>
      </linearGradient>
      <linearGradient id="bevel" x1="0" y1="0" x2="1" y2=".25">
        <stop stopColor="#d5e7ff"/><stop offset=".51" stopColor="#9cbefa"/><stop offset=".54" stopColor="#d2e3ff"/><stop offset="1" stopColor="#abccfa"/>
      </linearGradient>
      <linearGradient id="edge" x1="0" y1=".65" x2="1" y2=".3">
        <stop stopColor="#7bafff"/><stop offset=".5" stopColor="#345ade"/><stop offset="1" stopColor="#70a7ff"/>
      </linearGradient>
      <linearGradient id="circuit" x1="0" y1="0" x2="1" y2="0">
        <stop stopColor="#a7c8ff" stopOpacity="0"/><stop offset=".27" stopColor="#82afff"/><stop offset=".85" stopColor="#82afff"/><stop offset="1" stopColor="#9fbfff" stopOpacity=".12"/>
      </linearGradient>
      <pattern id="grid" width="16" height="16" patternUnits="userSpaceOnUse" x="2" y="4">
        <circle cx="3" cy="3" r="1" fill="#75a2fa" opacity=".32"/>
      </pattern>
      <filter id="shadow" x="-.3" y="-.5" width="1.7" height="2.2" colorInterpolationFilters="sRGB">
        <feGaussianBlur stdDeviation="5"/>
      </filter>
      <g id="base">
        <path d="M0 0v6q0 3 4 5l37 20q6 3 12 0l37-20q4-2 4-5V0" fill="url(#bevel)" stroke="#9fbff8" strokeWidth=".8"/>
        <path d="M4-5 41-25q6-3.2 12 0L90-5q8 4.5 0 9L53 24q-6 3.2-12 0L4 4q-8-4.5 0-9Z" fill="url(#panel)" stroke="#aac9fa"/>
        <path d="m6 2 36 19q5 2.7 10 0L89 1" stroke="white" strokeWidth="1.5"/>
      </g>
      <g id="node">
        <ellipse rx="6" ry="3.5" fill="#b1d0ff" stroke="#fff" strokeWidth="1.4"/>
        <ellipse cy="-1" rx="3.5" ry="2.2" fill="#4f87fc"/>
      </g>
    </defs>
    <path d="M70 12h296v135H70z" fill="url(#grid)" opacity=".65"/>
    <g stroke="url(#circuit)" strokeLinecap="round" strokeLinejoin="round">
      <path d="m1 82 56 0 65-36h54l50-27h101M16 123h74l53-30h140l60-32h60M26 49h37l34 19M150 132l60-33 76 0 53 29h75" strokeWidth=".85"/>
      <path d="m15 104 46 0 72-41M270 102l53-29h83M184 74l47-26 119 0" strokeDasharray="3 4" strokeWidth="1.5"/>
    </g>
    <use href="#node" x="59" y="82"/><use href="#node" x="90" y="123"/><use href="#node" x="325" y="73"/><use href="#node" x="343" y="128"/><use href="#node" x="276" y="19"/>
    <path d="m124 70 91 50 79-43" stroke="#80aafb" strokeWidth="2.7" strokeDasharray="3 6" strokeLinecap="round"/>
    <g transform="translate(81 72) scale(.83)">
      <ellipse cx="48" cy="15" rx="42" ry="20" fill="#6096ed" opacity=".22" filter="url(#shadow)"/>
      <use href="#base"/>
      <g transform="matrix(1 .52 0 1 12 -59)">
        <rect x="4" y="-3" width="67" height="48" rx="6" fill="url(#bevel)" stroke="#96b9fb"/>
        <rect width="67" height="48" rx="5.5" fill="#f4f9ff" stroke="#89aff5"/>
        <path d="M0 10h67V5a5 5 0 0 0-5-5H5Q0 0 0 5Z" fill="#afcbff"/>
        <g fill="white"><circle cx="6" cy="5" r="1.5"/><circle cx="11" cy="5" r="1.5"/><circle cx="16" cy="5" r="1.5"/></g>
        <path d="M7 30h13l6-10 8 18 6-13 3 5h16" stroke="#558cfa" strokeWidth="3.3" strokeLinecap="round" strokeLinejoin="round"/>
      </g>
    </g>
    <g transform="translate(247 67) scale(.93)">
      <ellipse cx="46" cy="15" rx="43" ry="20" fill="#4077c8" opacity=".27" filter="url(#shadow)"/>
      <use href="#base"/>
      <g transform="translate(0 -12)"><use href="#base"/></g>
      <g transform="matrix(1 -.52 0 1 14 -27)">
        <rect x="-4" y="-3" width="64" height="49" rx="7" fill="url(#edge)" stroke="#6f9df7"/>
        <rect width="64" height="49" rx="6" fill="url(#screen)" stroke="#8db4ff"/>
        <path d="M2 11h60" stroke="#b2d3ff" strokeWidth="1"/>
        <g fill="white"><circle cx="7" cy="6" r="1.4"/><circle cx="12" cy="6" r="1.4"/><circle cx="17" cy="6" r="1.4"/></g>
        <path d="m17 21 9 8-9 8m15 0h13" stroke="white" strokeLinecap="round" strokeLinejoin="round" strokeWidth="3.6"/>
      </g>
    </g>
    <g transform="translate(170 108)">
      <ellipse cx="47" cy="15" rx="44" ry="20" fill="#5485db" opacity=".32" filter="url(#shadow)"/>
      <use href="#base"/>
      <g transform="translate(0 -10)">
        <path d="M0 0v6q0 3 4 5l37 20q6 3 12 0l37-20q4-2 4-5V0" fill="url(#edge)" stroke="#3e6cdb"/>
        <path d="M4-5 41-25q6-3.2 12 0L90-5q8 4.5 0 9L53 24q-6 3.2-12 0L4 4q-8-4.5 0-9Z" fill="url(#screen)" stroke="#99c1ff"/>
        <path d="m11 11 6 3.2m4 2 3 1.5" stroke="#adfff0" strokeWidth="2.6" strokeLinecap="round"/>
        <ellipse cx="47" cy="-1" rx="30" ry="15" fill="#234bce" opacity=".38"/>
      </g>
      <g transform="translate(9 -17) scale(.81)"><use href="#base"/></g>
      <ellipse cx="47" cy="-19" rx="19" ry="10" stroke="#82abfa" strokeWidth="2"/>
      <ellipse cx="47" cy="-19" rx="12" ry="6" fill="#7daadf" opacity=".5"/>
      <path d="M47-20v-23" stroke="#4077f5" strokeWidth="3.5" strokeDasharray="3 5" strokeLinecap="round"/>
      <circle cx="47" cy="-51" r="12.5" fill="#fff" fillOpacity=".9" stroke="#b4d3fc"/>
      <circle cx="47" cy="-51" r="8" fill="#22c49d"/>
      <path d="m43-51 2.8 3 5.2-6" stroke="white" strokeLinecap="round" strokeLinejoin="round" strokeWidth="2"/>
    </g>
    <g stroke="#7ba8f9" strokeWidth="1.7" strokeLinecap="round"><path d="M79 31h6m-3-3v6M353 91h8m-4-4v8M190 16h6m-3-3v6"/></g>
  </svg>
}
