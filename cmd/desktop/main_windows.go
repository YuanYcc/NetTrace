//go:build desktop

package main

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"nettrace/frontend"
	"nettrace/internal/app"
)

type Native struct {
	ctx     context.Context
	session *app.Session
}

func (n *Native) Save(id, format string, reveal bool) (bool, error) {
	data, err := n.session.Export(id, format, reveal)
	if err != nil {
		return false, err
	}
	name := "NetTrace-report"
	if id == "example" {
		name = "NetTrace-example"
	}
	if format == "brief" {
		format = "md"
		name += "-brief"
	}
	return n.saveFile(data, format, name)
}

func (n *Native) SaveComparison(a, b, format string, reveal, english bool) (bool, error) {
	data, err := n.session.ExportComparison(a, b, format, reveal, english)
	if err != nil {
		return false, err
	}
	return n.saveFile(data, format, "NetTrace-comparison")
}

func (n *Native) saveFile(data, format, name string) (bool, error) {
	if format != "md" && format != "json" {
		return false, errors.New("请选择 Markdown 或 JSON 格式")
	}
	file, err := runtime.SaveFileDialog(n.ctx, runtime.SaveDialogOptions{
		Title: "保存诊断报告", DefaultFilename: name + "." + format,
		Filters: []runtime.FileFilter{{DisplayName: "NetTrace 报告 (*." + format + ")", Pattern: "*." + format}},
	})
	if err != nil {
		return false, errors.New("无法打开保存窗口")
	}
	if file == "" {
		return false, nil
	}
	if !strings.HasSuffix(strings.ToLower(file), "."+format) {
		return false, errors.New("请保留报告文件的扩展名")
	}
	if err = os.WriteFile(file, []byte(data), 0600); err != nil {
		return false, errors.New("保存失败，请选择有写入权限的文件夹")
	}
	return true, nil
}

func (n *Native) Copy(id, format string, reveal bool) error {
	text, err := n.session.Export(id, format, reveal)
	if err != nil {
		return err
	}
	return n.copyText(text)
}

func (n *Native) CopyComparison(a, b, format string, reveal, english bool) error {
	text, err := n.session.ExportComparison(a, b, format, reveal, english)
	if err != nil {
		return err
	}
	return n.copyText(text)
}

func (n *Native) copyText(text string) error {
	if runtime.ClipboardSetText(n.ctx, text) != nil {
		return errors.New("剪贴板暂不可用，请重试或保存文件")
	}
	return nil
}

func (n *Native) SelectRepo() (string, error) {
	return runtime.OpenDirectoryDialog(n.ctx, runtime.OpenDialogOptions{Title: "选择需要排查的本地 Git 仓库"})
}

func main() {
	assets, err := fs.Sub(frontend.Assets, "dist")
	if err != nil {
		panic(err)
	}
	s := &app.Session{}
	n := &Native{session: s}
	messages := windows.DefaultMessages()
	messages.MissingRequirements = "NetTrace 运行环境"
	messages.ContactAdmin = "启动图形界面需要 Microsoft Edge WebView2。请从 Microsoft 官方渠道安装运行时，或在终端使用 nettrace.exe。"
	messages.Webview2NotInstalled = "未找到 Microsoft Edge WebView2"
	opts := &options.App{
		Title: "NetTrace", Width: 1152, Height: 800, MinWidth: 820, MinHeight: 600,
		BackgroundColour: options.NewRGB(246, 248, 252),
		Windows:          &windows.Options{WebviewIsTransparent: false, IsZoomControlEnabled: true, Theme: windows.SystemDefault, WindowClassName: "NetTrace", DLLSearchPaths: windows.DLLSearchSystem32, Messages: messages},
		DragAndDrop:      &options.DragAndDrop{DisableWebViewDrop: true},
		AssetServer: &assetserver.Options{Assets: assets, Middleware: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'")
				next.ServeHTTP(w, r)
			})
		}},
		Bind:       []any{s, n},
		OnStartup:  func(ctx context.Context) { n.ctx = ctx },
		OnShutdown: func(_ context.Context) { s.Cancel(); s.Clear() },
	}
	configure(opts)
	if err = wails.Run(opts); err != nil {
		os.Exit(1)
	}
}
