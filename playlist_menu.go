package songloft

import (
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) playlistMenu(m *ui.Menu, pl pluginapi.Playlist) {
	m.Item("播放").OnClick(func() {
		if cat := h.state.Catalog(); cat != nil {
			l := cat.ListForRoute(pl.ID, "playlist", pl.Ref)
			PlayList(h.host.Player(), l, 0)
		}
	})
	m.Item("随机播放").OnClick(func() {
		if cat := h.state.Catalog(); cat != nil {
			l := cat.ListForRoute(pl.ID, "playlist", pl.Ref)
			ShuffleList(h.scope, h.host.Player(), l, h.host.Post)
		}
	})
	m.Separator()
	m.Item("重命名").OnClick(func() {
		h.RequestRename(pl)
	})
	m.Item("删除歌单").OnClick(func() {
		h.RequestDelete(pl)
	})
}
