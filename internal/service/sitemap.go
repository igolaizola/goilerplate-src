package service

import (
	"encoding/xml"
	"log/slog"
	"strings"
	"time"

	"github.com/igolaizola/goilerplate/internal/model"
)

var publicRoutes = []struct {
	Path       string
	Priority   string
	ChangeFreq string
}{
	{"/", "1.0", "daily"},
	{"/blog", "0.8", "daily"},
	{"/docs", "0.8", "weekly"},
	{"/auth", "0.3", "monthly"},
	{"/auth/password", "0.3", "monthly"},
}

type SitemapService struct {
	blogService *BlogService
	docsService *DocsService
	baseURL     string
}

func NewSitemapService(
	blogService *BlogService,
	docsService *DocsService,
	baseURL string,
) *SitemapService {
	return &SitemapService{
		blogService: blogService,
		docsService: docsService,
		baseURL:     strings.TrimSuffix(baseURL, "/"),
	}
}

func (s *SitemapService) GenerateSitemap() ([]byte, error) {
	sitemap := model.Sitemap{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	sitemap.URLs = append(sitemap.URLs, s.staticURLs()...)
	blogURLs, err := s.blogURLs()
	if err != nil {
		slog.Warn("failed to get blog URLs for sitemap", "error", err)
	} else {
		sitemap.URLs = append(sitemap.URLs, blogURLs...)
	}
	sitemap.URLs = append(sitemap.URLs, s.docsURLs()...)
	output, err := xml.MarshalIndent(sitemap, "", "  ")
	if err != nil {
		return nil, err
	}
	return []byte(xml.Header + string(output)), nil
}

func (s *SitemapService) staticURLs() []model.SitemapURL {
	today := time.Now().Format("2006-01-02")
	urls := make([]model.SitemapURL, 0, len(publicRoutes))
	for _, route := range publicRoutes {
		urls = append(urls, model.SitemapURL{
			Loc: s.baseURL + route.Path, LastMod: today,
			ChangeFreq: route.ChangeFreq, Priority: route.Priority,
		})
	}
	return urls
}
func (s *SitemapService) blogURLs() ([]model.SitemapURL, error) {
	posts, err := s.blogService.Posts()
	if err != nil {
		return nil, err
	}
	today := time.Now().Format("2006-01-02")
	urls := make([]model.SitemapURL, 0, len(posts))
	for _, post := range posts {
		lastModified := today
		if !post.Date.IsZero() {
			lastModified = post.Date.Format("2006-01-02")
		}
		urls = append(urls, model.SitemapURL{
			Loc: s.baseURL + "/blog/" + post.Slug, LastMod: lastModified,
			ChangeFreq: "weekly", Priority: "0.7",
		})
	}
	return urls, nil
}
func (s *SitemapService) docsURLs() []model.SitemapURL {
	if err := s.docsService.BuildDocsTree(); err != nil {
		slog.Warn("failed to build docs tree for sitemap", "error", err)
		return nil
	}
	today := time.Now().Format("2006-01-02")
	var urls []model.SitemapURL
	for _, page := range s.docsService.FlatDocsList() {
		if page.HTMLContent == "" && len(page.Children) > 0 {
			continue
		}
		priority := "0.6"
		if strings.Count(page.Slug, "/") == 0 {
			priority = "0.8"
		} else if strings.Count(page.Slug, "/") == 1 {
			priority = "0.7"
		}
		urls = append(urls, model.SitemapURL{
			Loc: s.baseURL + "/docs/" + page.Slug, LastMod: today,
			ChangeFreq: "weekly", Priority: priority,
		})
	}
	return urls
}
