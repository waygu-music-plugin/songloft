package songloft

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/sdk/pluginapi"
	backend "github.com/waygu-music-plugin/songloft/internal/client"
)

func (h *Home) folderChanges() *ui.Signal[uint64] {
	if h.folderRevision == nil {
		h.folderRevision = ui.NewSignal(uint64(0))
	}
	return h.folderRevision
}

func (h *Home) loadFolder(path string) {
	if h.state == nil || !h.state.Connected() {
		return
	}
	client := h.state.Client()
	if client == nil {
		return
	}
	h.folderPath = path
	h.folderLoading = true
	h.folderError = ""
	changes := h.folderChanges()
	request := ui.Untrack(changes.Get) + 1
	changes.Set(request)
	gen, ctx := h.state.Generation(), h.scope

	go func() {
		res, err := client.ListFolders(ctx, path, "")
		if h.host != nil {
			h.postResult(ctx, func() {
				if gen != h.state.Generation() || h.folderPath != path || ui.Untrack(changes.Get) != request {
					return
				}
				h.folderLoading = false
				if err != nil {
					h.folderError = err.Error()
				} else {
					var songs []pluginapi.Track
					for _, s := range res.Songs {
						if tr, ok := backend.ToTrack(&s, h.state.Liked(s.ID)); ok {
							songs = append(songs, tr)
						}
					}
					h.folderData = backend.FolderPage{
						Path:       res.Path,
						ParentPath: res.ParentPath,
						Folders:    res.Folders,
						Songs:      songs,
					}
					h.updateFolderCrumbs(path)
				}
				changes.Set(request + 1)
			})
		}
	}()
}

func (h *Home) openFolder(path, name string) {
	h.Open(Route{Page: PageFolders, Query: path})
}

func (h *Home) updateFolderCrumbs(path string) {
	path = strings.Trim(strings.TrimSpace(path), "/")
	if path == "" {
		h.folderCrumbs = []folderCrumb{{Path: "", Name: "文件夹"}}
		return
	}
	parts := strings.Split(path, "/")
	crumbs := []folderCrumb{{Path: "", Name: "文件夹"}}
	cur := ""
	for _, part := range parts {
		if part == "" {
			continue
		}
		if cur == "" {
			cur = part
		} else {
			cur += "/" + part
		}
		crumbs = append(crumbs, folderCrumb{Path: cur, Name: part})
	}
	h.folderCrumbs = crumbs
}

func folderTile(size, radius, icon float32) ui.Element {

	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Radius(radius), style.Background(style.Palette.Accent.Alpha(0.12)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		ui.Icon(iconFolder).Style(style.Width(icon), style.Height(icon), style.TextColor(style.Palette.Accent))
	})
}

func (h *Home) folderCrumbBar() {
	crumbs := h.folderCrumbs
	if len(crumbs) == 0 {
		crumbs = []folderCrumb{{Path: "", Name: "文件夹"}}
	}
	ui.Row().Style(style.Gap(4), style.Align(style.Center), style.MinWidth(0)).Children(func() {

		for i, crumb := range crumbs {
			if i > 0 {
				ui.Text("›").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			}
			idx := i
			cr := crumb
			isLast := i == len(crumbs)-1
			b := ui.ButtonBase().Key(fmt.Sprintf("songloft-folder-crumb-%d-%s", idx, cr.Path)).FocusRing(false).Label(cr.Name).Style(style.Shrink(1), style.MinWidth(0))
			color := style.Palette.Accent

			if isLast {
				color = style.Palette.Text
			} else {
				b.Style(style.Hover(style.TextColor(style.Palette.Text)))
			}
			b.Children(func() {
				weight := 600
				if isLast {
					weight = 700
				}
				ui.Text(cr.Name).Style(style.FontSize(12), style.FontWeight(style.Weight(weight)), style.TextColor(color), style.SingleLine(true))
			})

			b.OnClick(func() {
				if !isLast {
					h.openFolder(cr.Path, cr.Name)
				}
			})
		}
	})
}

func (h *Home) folderHeaderSkeleton() {
	ui.Row().Style(style.Gap(28), style.Align(style.End), style.Padding(0, 12, 26, 12)).Children(func() {
		bone(14).Style(style.Width(212), style.Height(212))
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(8)).Children(func() {
			textBone(12, 1.3).Style(style.Width(120))
			textBone(30, 1.2).Style(style.Width(style.Percent(48)))
			textBone(13, 1.3).Style(style.Width(180))
			ui.Row().Style(style.Gap(10), style.Margin(10, 0, 0, 0), style.Align(style.Center)).Children(func() {
				bone(18).Style(style.Width(92), style.Height(36))
				bone(18).Style(style.Width(120), style.Height(36))
			})
		})
	})
}

func (h *Home) folderHeader(page backend.FolderPage) {
	name := "文件夹"
	if len(h.folderCrumbs) > 0 {
		name = h.folderCrumbs[len(h.folderCrumbs)-1].Name
	}
	ui.Row().Style(style.Gap(28), style.Align(style.End), style.Padding(0, 12, 26, 12)).Children(func() {
		folderTile(212, 14, 72).Style(style.Shadow(style.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: style.RGBA(0, 0, 0, 0.18)}))
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(8)).Children(func() {
			h.folderCrumbBar()
			ui.Text(name).Style(style.FontSize(30), style.FontWeight(800), style.LetterSpacing(-0.6), style.MaxLines(2), style.LineHeight(1.2))
			meta := []string{"Songloft"}
			if n := len(page.Folders); n > 0 {
				meta = append(meta, fmt.Sprintf("%d 个文件夹", n))
			}
			if n := len(page.Songs); n > 0 {
				meta = append(meta, fmt.Sprintf("%d 首", n))
			}
			if len(page.Folders) == 0 && len(page.Songs) == 0 {
				meta = append(meta, "空文件夹")
			}
			ui.Text(strings.Join(meta, " · ")).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Gap(10), style.Margin(10, 0, 0, 0), style.Align(style.Center)).Children(func() {
				if len(page.Songs) > 0 {
					actionPill("songloft-folder-play", iconPlay, "播放", true).OnClick(func() {
						if player := h.host.Player(); player != nil {
							player.PlayQueue(page.Songs, 0)
						}
					})
					actionPill("songloft-folder-shuffle", iconShuffle, "随机播放", false).OnClick(func() {
						if player := h.host.Player(); player != nil {
							player.PlayQueue(shuffleTracks(page.Songs), 0)
						}
					})
				}
				if page.ParentPath != "" || h.folderPath != "" {
					actionPill("songloft-folder-back", nil, "返回上级", false).OnClick(func() {
						h.Open(Route{Page: PageFolders, Query: page.ParentPath})
					})
				}
			})
		})
	})
}

func (h *Home) folderRow(folder backend.FolderItem) {
	row := ui.ButtonBase().Key("songloft-folder-row-"+folder.Path).Style(style.Height(54), style.Padding(0, 12, 0, 12), style.Gap(14), style.Radius(10), style.Align(style.Center)).FocusRing(false).Label(folder.Name)

	row.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.05))))
	row.OnClick(func() {
		h.openFolder(folder.Path, folder.Name)
	})
	row.Children(func() {
		ui.Box().Style(style.Width(26))
		folderTile(38, 6, 18)
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Text(folder.Name).Style(style.FontSize(14), style.FontWeight(500), style.SingleLine(true))
			note := "子文件夹"
			if folder.SongCount > 0 {
				note = fmt.Sprintf("%d 首", folder.SongCount)
			}
			ui.Text(note).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		})
		ui.Text("›").Style(style.FontSize(18), style.TextColor(style.Palette.TextMuted), style.Margin(0, 8, 0, 0))
	})
}

func (h *Home) folderPage() {
	ui.DynamicOn(h.folderChanges().Get, func(uint64) { h.folderContents() })
}

func (h *Home) folderContents() {
	if h.folderLoading {
		h.platformTrackSkeleton(TrackView{
			ShowAlbum:      true,
			HeaderSkeleton: h.folderHeaderSkeleton,
		})
		return
	}

	if h.folderError != "" {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(10)).Children(func() {
			ui.Icon(iconFolder).Style(style.Width(48), style.Height(48), style.TextColor(style.Palette.TextMuted))
			msg := h.folderError
			if strings.Contains(msg, "strconv.ParseInt") || strings.Contains(msg, "无效的歌曲ID") {
				msg = "当前 Songloft 服务器版本暂不支持按文件夹层级浏览，请在音乐库或歌单中浏览歌曲。"
			}
			ui.Text("加载目录失败").Style(style.FontSize(17), style.FontWeight(700))
			ui.Text(msg).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
			actionPill("songloft-folder-retry", iconReload, "重试", true).OnClick(func() {
				h.loadFolder(h.folderPath)
			})
		})
		return
	}

	page := h.folderData
	tracks := page.Songs
	view := TrackView{
		ShowAlbum: true,
		OnPlay: func(at int) {
			if p := h.host.Player(); p != nil {
				p.PlayQueue(tracks, at)
			}
		},
		Liked:    h.state.Liked,
		Favorite: h.RequestFavorite,
		Menu: func(m *ui.Menu, tr *pluginapi.Track, _ int64) {
			if tr != nil {
				h.trackMenu(m, *tr, nil)
			}
		},
	}

	rows := 1 + len(page.Folders) + len(tracks)
	h.pageList("songloft-folder-"+h.folderPath, h.folderListState, rows, func(i int) {
		if i == 0 {
			h.folderHeader(page)
			return
		}
		i--
		if i < len(page.Folders) {
			folder := page.Folders[i]
			h.folderRow(folder)
			return
		}
		i -= len(page.Folders)
		tr := &tracks[i]

		h.trackRow(i, tr, view)
	})
}

func shuffleTracks(tracks []pluginapi.Track) []pluginapi.Track {
	out := append([]pluginapi.Track(nil), tracks...)
	for i := len(out) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		out[i], out[j] = out[j], out[i]
	}
	return out
}
