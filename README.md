# Website Template Studio

Go 企业网站模板展示站。首页展示模板列表，点击进入独立的完整首页预览。

## 启动

需要 Go 1.23 或更新版本，无需数据库、npm 或第三方 Go 依赖。

```sh
go run main.go
```

访问 http://localhost:8888 。指定端口：

```sh
go run main.go -addr :8086
```

## 页面

- `/`：模板列表，嵌入真实页面作为缩略预览。
- `/preview/1`：经典企业，对应 jpmbv 的 `tpl_no=1`。
- `/preview/2`：清新现代，对应 jpmbv 的 `tpl_no=2`。
- `/?tpl_no=1`、`/?tpl_no=2`：跳转到对应预览。

页面与样式基于 `../jpmbv` 的两个模板独立复制，不依赖参考项目的运行环境。模板使用相同的虚构企业数据，便于比较布局。首屏使用各模板内置配色，与 jpmbv 未配置自定义首屏背景时一致。联系表单仅用于展示，提交时提示内容未发送或保存；验证码为固定 DEMO 示意图。

## 维护

- `main.go`：模板目录、演示数据、路由与启动入口。
- `html/gallery.html`、`static/css/gallery.css`：列表首页。
- `html/template-1.html`、`html/template-2.html`：两套企业首页。
- `html/partials/`：各模板的样式与交互脚本。
- `html/toolbar.html`：预览导航与演示表单处理。
- `static/images/`：本地演示插图。

HTML 和静态资源使用 `go:embed` 打包，修改后需重新启动。预览页面沿用原模板的 Tailwind CDN、Google Fonts 与 Font Awesome CDN，加载完整样式需要联网。

```sh
go test ./...
go vet ./...
go build -o /tmp/website-template main.go
```

首页 `/` 展示收费标准，`/templates` 展示模板列表，`/contact` 展示微信联系方式。

`/admin-demo` 提供内容编辑和即时预览。启动前可用环境变量 `SLZ_WECHAT_ID` 填写公开微信号。将工作室微信二维码保存为 `static/images/wechat-qr.png`，重新启动后会显示在联系页。
