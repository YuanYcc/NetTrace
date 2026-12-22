//go:build desktop && smoketest

// This verification binary is built only by Windows CI. The test uses the actual
// WebView2 DOM, generated Wails bindings and a temporary loopback service.
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Verification struct{ ctx context.Context }

// Finish accepts only a small numeric step indicator, never page contents or runtime errors.
func (v *Verification) Finish(step int) {
	os.WriteFile("desktop-smoke.txt", []byte(fmt.Sprint(step)), 0600)
	runtime.Quit(v.ctx)
}

func configure(opts *options.App) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" && r.URL.Path == "/" {
			w.WriteHeader(204)
			return
		}
		w.WriteHeader(400)
	}))
	v := &Verification{}
	opts.Bind = append(opts.Bind, v)
	opts.OnDomReady = func(ctx context.Context) {
		v.ctx = ctx
		runtime.WindowExecJS(ctx, fmt.Sprintf(`(async function(){
            const delay = () => new Promise(r => setTimeout(r,100))
            let step=1
            try {
                for(let i=0; i<150 && !document.querySelector('.app-choice'); ++i) await delay()
                if(document.querySelectorAll('.app-choice').length!==4)throw Error()
                step=2
                const session=window.go.app.Session
                const meta=await session.Info()
                if(meta.platform!=='windows'||meta.guides.length<10)throw Error()
                step=3
                const pending=session.Check({app:'codex',target:%q,policy:'direct',browser:'unknown',watch:2,timeout:3,wsPath:'',distro:''})
                let observed=false
                for(let i=0;i<40&&!observed;i++){
                    await delay()
                    const progress=await session.Progress()
                    observed=progress.host>0&&progress.wsl===0
                }
                const item=await pending
                if(!observed||(await session.Progress()).host!==0)throw Error()
                if(item.report.example||item.report.environments[0].routes[0].http.http!==204)throw Error()
                step=4
                const text=await session.Export(item.id,'md',false)
                if(text.includes('127.0.0.1')||!text.includes('204'))throw Error()
                step=5
                document.querySelector('.sample-button').click()
                for(let i=0;i<50&&!document.querySelector('.example-banner');i++)await delay()
                if(!document.querySelector('.example-banner')||!document.querySelector('table'))throw Error()
                step=6
                document.querySelector('.top-tools .primary').click()
                for(let i=0;i<50&&!document.querySelector('.report-preview')?.textContent;i++)await delay()
                const report=document.querySelector('.report-preview').textContent
                if(!report.includes('wsl_proxy_loopback')||report.includes('api.example.com'))throw Error()
                step=0
            } finally {window.go.main.Verification.Finish(step)}
        })()`, server.URL))
	}
	go func() {
		time.Sleep(60 * time.Second)
		os.Exit(3)
	}()
}
