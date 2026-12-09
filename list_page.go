package songloft

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	backend "github.com/waygu-music-plugin/songloft/internal/client"
)

func (h *Home) listHeader(l *List) {
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 0, 26, 0)).Children(func() {
		h.coverAtSize(l.Cover(), 212, 14).Style(s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: s.RGBA(0, 0, 0, 0.24)}))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Text(l.Name).Style(s.FontSize(30), s.FontWeight(800), s.LetterSpacing(-0.6), s.MaxLines(2), s.LineHeight(1.2))
			meta := []string{"Songloft"}
			if l.Sub != "" {
				meta = append(meta, l.Sub)
			}
			if l.Pages != nil && l.Pages.Total() >= 0 {
				meta = append(meta, fmt.Sprintf("%d 首", l.Pages.Total()))
			}
			if len(meta) > 0 {
				ui.Text(strings.Join(meta, " · ")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			}
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				actionPill("songloft-list-play", iconPlay, "播放", true).OnClick(func() {
					PlayList(h.host.Player(), l, 0)
				})
				shuffleLabel := "随机播放"
				if l.shuffling() {
					shuffleLabel = "正在准备…"
				}
				actionPill("songloft-list-shuffle", iconShuffle, shuffleLabel, false).OnClick(func() {
					ShuffleList(h.scope, h.host.Player(), l, h.host.Post)
				})
				if l.Spec.Kind == ListRecent || l.ID == backend.RecentID {
					actionPill("songloft-list-clear-recent", iconTrash, "清空", false).OnClick(func() {
						h.ClearRecent()
					})
				}
				ui.Box().Style(s.Grow(1))
				if control, ok := h.listSort(l); ok {
					control.button("songloft-list-sort")
				}
			})
		})
	})
}

func (h *Home) listHeaderSkeleton(l *List) {
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 0, 26, 0)).Children(func() {
		bone(14).Style(s.Width(212), s.Height(212))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			textBone(30, 1.2).Style(s.Width(s.Percent(48)))
			textBone(13, 1.3).Style(s.Width(180))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				bone(18).Style(s.Width(92), s.Height(36))
				bone(18).Style(s.Width(120), s.Height(36))
				ui.Box().Style(s.Grow(1))
				if _, ok := h.listSort(l); ok {
					bone(15).Style(s.Width(96), s.Height(30))
				}
			})
		})
	})
}

func (h *Home) listPage() {
	catalog := h.state.Catalog()
	kind := h.route.Kind
	if kind == "" {
		if h.route.Page == "artist" {
			kind = "artist"
		} else if h.route.Page == "album" {
			kind = "album"
		}
	}
	l := catalog.ListForRoute(h.route.ID, kind, h.route.Query)
	if h.route.Page == PageLibrary {
		l = catalog.ListForRoute(backend.LibraryID, "library", "")
	}

	if l != nil && l.Pages != nil {
		h.renderTracks(l.Pages, TrackView{
			Title: l.Name, Sub: l.Kind, Cover: l.Cover(),
			OnPlay: func(i int) { PlayList(h.host.Player(), l, i) },

			Header: func() {
				h.listHeader(l)
			},
			HeaderSkeleton: func() {
				h.listHeaderSkeleton(l)
			},
			Menu: func(m *ui.Menu, tr *pluginapi.Track, index int64) {
				if tr != nil {
					h.trackMenu(m, *tr, l)
				}
			},
			Liked:     h.state.Liked,
			Favorite:  h.RequestFavorite,
			ShowAlbum: l.Spec.Kind != ListAlbum,
		})
	} else {
		h.platformTrackSkeleton(TrackView{
			HeaderSkeleton: func() {
				h.listHeaderSkeleton(nil)
			},
		})
	}
}

func (h *Home) trackMenu(m *ui.Menu, tr pluginapi.Track, l *List) {
	if h.host != nil {
		m.Item("复制歌名").OnClick(func() {
			h.host.CopyText(tr.Name)
		})
		m.Item("复制歌名和歌手").OnClick(func() {
			h.host.CopyText(tr.Name + " - " + tr.ArtistNames())
		})
		if player := h.host.Player(); player != nil {
			m.Item("添加到队列").OnClick(func() {
				player.AppendQueue([]pluginapi.Track{tr})
			})
		}
	}
	if h.state == nil || !h.state.Connected() {
		return
	}

	currentPlID := int64(0)
	if l != nil && l.Spec.Kind == ListPlaylist && l.ID != backend.FavoritesID && l.ID != backend.RecentID && l.ID != backend.LibraryID {
		currentPlID = l.ID
	} else if h.route.Page == PagePlaylist && h.route.ID != backend.FavoritesID && h.route.ID != backend.RecentID && h.route.ID != backend.LibraryID {
		currentPlID = h.route.ID
	}

	pls := h.state.Playlists()
	m.Separator()
	m.Submenu("添加到歌单", func(sm *ui.Menu) {
		sm.Item("新建歌单…").OnClick(func() {
			h.RequestNewPlaylist([]pluginapi.Track{tr})
		})
		for _, pl := range pls {
			pl := pl

			if pl.ID != currentPlID {
				sm.Item(pl.Name).OnClick(func() {
					h.RequestAddTracks(pl, []pluginapi.Track{tr})
				})
			}
		}
	})

	if currentPlID != 0 {
		var currentPl *pluginapi.Playlist
		for _, pl := range pls {
			if pl.ID == currentPlID {
				currentPl = &pl
				break
			}
		}
		if currentPl == nil && l != nil && l.Spec.Ref != "" {
			currentPl = h.state.FindPlaylistByRef(l.Spec.Ref)
		}
		if currentPl != nil {
			m.Separator()
			m.Item("从歌单中移除").OnClick(func() {
				h.RequestRemoveTrack(*currentPl, tr)
			})
		}
	}

	if (l != nil && (l.Spec.Kind == ListRecent || l.ID == backend.RecentID)) || (h.route.Page == PagePlaylist && h.route.ID == backend.RecentID) {
		m.Separator()
		m.Item("从最近播放中移除").OnClick(func() {
			h.RemoveRecent(tr.ID)
		})
	}
}
