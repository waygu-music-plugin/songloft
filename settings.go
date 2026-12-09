package songloft

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	backend "github.com/waygu-music-plugin/songloft/internal/client"
)

func (h *Home) openConnection() {
	cfg := toConnectionConfig(h.state.Config())
	h.formAddress = cfg.Address
	h.formUser = cfg.Username
	h.connectionOpen.Set(true)
	h.host.OpenSettings()
}

func (h *Home) disconnect() {
	_ = h.runtime.Disconnect(context.Background())
}

func (h *Home) settingsView() {
	c := ui.Current()
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	t := *c.Theme()

	c.Root().Style(s.Background(t.Background))
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24, 28, 32, 28), s.Gap(8)).Children(func() {

		ui.Text(backend.DefaultProfile.Name).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(t.TextMuted), s.Margin(14, 4, 4, 4))

		ui.Column().Style(s.Radius(12), s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border)).Dividers(s.Rule{Width: 1, Color: t.Border}).Children(func() {
			var cfg connectionConfig
			if h.runtime != nil {
				cfg = h.runtime.Config()
			}
			ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
					name := "未连接"
					desc := "连接后可播放音乐库、专辑、歌手和歌单"
					if h.state.Connected() {
						name = cfg.Username
						if name == "" {
							name = backend.DefaultProfile.Name
						}
						desc = "已连接 · " + cfg.Address
					}
					if err := h.state.Error(); err != nil {
						desc = "连接失败：" + err.Error()
					}
					ui.Text(name).Style(s.FontSize(13.5), s.FontWeight(500))

					ui.Text(desc).Style(s.FontSize(12), s.TextColor(t.TextMuted))
				})
				label := "连接…"
				if h.state.Connected() {
					label = "重新连接…"
				}
				actionPill("songloft-connection-open", iconServer, label, true).OnClick(func() {
					h.openConnection()
				})

				if h.state.Connected() {
					actionPill("songloft-disconnect", iconSignOut, "断开", false).OnClick(func() {
						h.disconnect()
					})
				}
			})
		})
		h.desktopSettings()
	})
	h.connectionDialog()
}
