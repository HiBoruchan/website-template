package main

import (
	"bytes"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed html static
var assets embed.FS

type TemplateInfo struct{ ID, Name, English, Description, Style string }

var catalog = []TemplateInfo{
	{"1", "经典企业", "Classic Corporate", "沉稳的深色首屏，搭配公司快照与横向业务展示。", "classic"},
	{"2", "清新现代", "Modern Editorial", "通透的浅色布局，搭配大幅视觉与网格业务展示。", "modern"},
}

func demoData() map[string]any {
	return map[string]any{
		"Site":    map[string]any{"MetaTitle": "青葉商事株式会社｜企業サイトデモ", "SiteName": "青葉商事株式会社", "MetaDescription": "人とビジネスをつなぎ、新しい可能性を。確かな品質と柔軟な提案で、お客様の未来を支えます。", "HeroTitle": "信頼をつなぎ、\n未来をひらく。", "HeroSubtitle": "CONNECTING PEOPLE & POSSIBILITIES", "ContactButtonText": "お問い合わせ", "HeroBackgroundURL": "", "LogoURL": "", "Keywords": "企業,事業紹介,デモ", "ShowCompanyStats": true, "ShowcaseTitle": "製品・事例紹介"},
		"Company": map[string]string{"CompanyName": "青葉商事株式会社", "PostalCode": "100-0005", "Address": "東京都千代田区丸の内（デモ用住所）", "Phone": "03-0000-0000", "BusinessHours": "平日 9:00–18:00", "EstablishedDate": "2010年4月", "Capital": "3,000万円", "Representative": "山田 太郎（サンプル）", "IntroText": "私たちは、人と企業の可能性を信じ、地域社会とともに成長する企業です。\n豊富な経験と専門知識を活かし、ビジネスの課題に向き合い、最適な解決策をご提案します。"},
		"Businesses": []map[string]string{
			{"Title": "貿易・流通事業", "Description": "国内外のネットワークを活かし、高品質な製品をお届けします。調達から物流まで、一貫したサービスをご提供します。", "ImageURL": "/static/images/business-1.svg"},
			{"Title": "ビジネスサポート", "Description": "お客様の課題を丁寧に伺い、事業の成長をサポート。経験豊富なチームが、最適なプランをご提案します。", "ImageURL": "/static/images/business-2.svg"},
			{"Title": "地域共創事業", "Description": "地域のパートナーと連携し、新たな価値を創造。持続可能な社会に向けた取り組みを進めています。", "ImageURL": "/static/images/business-3.svg"}},
		"ShowcaseItems": []map[string]string{
			{"Title": "物流ネットワークの構築", "Description": "拠点間の連携を強化し、安定した供給体制を実現した事例です。", "ImageURL": "/static/images/business-1.svg", "DetailURL": ""},
			{"Title": "地域パートナーとの共創", "Description": "地域の魅力と新しいアイデアをつなぐプロジェクトです。", "ImageURL": "/static/images/business-3.svg", "DetailURL": ""}},
		"BusinessSummary": "貿易・流通事業 / ビジネスサポート / 地域共創事業", "ContactError": "", "ContactMessage": "デモ画面です。入力内容は送信・保存されません。", "ContactCaptchaID": "demo",
	}
}

type studioPage struct {
	Page, Title, WeChatID string
	HasQRCode             bool
	Templates             []TemplateInfo
}

func newHandler() (http.Handler, error) {
	gallery, err := template.ParseFS(assets, "html/gallery.html", "html/admin-demo.html")
	if err != nil {
		return nil, err
	}
	previews := map[string]*template.Template{}
	for _, item := range catalog {
		partial := "html/partials/index-assets.html"
		if item.ID == "2" {
			partial = "html/partials/index-assets-tpl02.html"
		}
		t, err := template.ParseFS(assets, partial, "html/template-"+item.ID+".html", "html/toolbar.html")
		if err != nil {
			return nil, err
		}
		previews[item.ID] = t
	}
	mux := http.NewServeMux()
	static, _ := fs.Sub(assets, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	render := func(w http.ResponseWriter, t *template.Template, name string, data any) {
		var b bytes.Buffer
		if err := t.ExecuteTemplate(&b, name, data); err != nil {
			log.Print(err)
			http.Error(w, "页面渲染失败", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b.Bytes())
	}
	wechatID := os.Getenv("SLZ_WECHAT_ID")
	if wechatID == "" {
		wechatID = "myboyee"
	}
	_, qrErr := fs.Stat(assets, "static/images/wechat-qr.png")
	renderStudio := func(w http.ResponseWriter, page, title string) {
		render(w, gallery, "gallery.html", studioPage{
			Page: page, Title: title, Templates: catalog,
			WeChatID: wechatID, HasQRCode: qrErr == nil,
		})
	}
	mux.HandleFunc("GET /cases", func(w http.ResponseWriter, r *http.Request) {
		renderStudio(w, "cases", "客户案例")
	})
	mux.HandleFunc("GET /templates", func(w http.ResponseWriter, r *http.Request) {
		renderStudio(w, "templates", "风格选择")
	})
	mux.HandleFunc("GET /admin-demo", func(w http.ResponseWriter, r *http.Request) {
		render(w, gallery, "admin-demo.html", nil)
	})
	mux.HandleFunc("GET /contact", func(w http.ResponseWriter, r *http.Request) {
		renderStudio(w, "contact", "联系我们")
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if id := r.URL.Query().Get("tpl_no"); id != "" {
			if previews[id] == nil {
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, "/preview/"+id, http.StatusFound)
			return
		}
		renderStudio(w, "home", "收费标准")
	})
	mux.HandleFunc("GET /preview/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		t := previews[id]
		if t == nil {
			http.NotFound(w, r)
			return
		}
		data := demoData()
		data["TemplateID"] = id
		data["Embedded"] = r.URL.Query().Get("embed") == "1"
		render(w, t, "index", data)
	})
	return mux, nil
}

func main() {
	addr := flag.String("addr", ":8888", "HTTP listen address")
	flag.Parse()
	handler, err := newHandler()
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	fmt.Printf("模板展示站：http://localhost%s\n", *addr)
	log.Fatal(server.ListenAndServe())
}
