package main

import (
	_ "embed"
	"fmt"
	"html/template"
	"math"

	"time"
)

//go:embed monitor.html
var monitorHTML string
var dashboard = template.Must(template.New("monitor").Funcs(languageFuncs).Parse(monitorHTML + languageTemplate))

func rate(b float64) string {
	if b >= 1024*1024 {
		return fmt.Sprintf("%.2f MiB/s", b/1048576)
	}
	return fmt.Sprintf("%.1f KiB/s", b/1024)
}

type lane struct {
	ID, Active, Retries, Load int
	State, Down, Up, Delay    string
	Online                    bool
}
type metrics struct {
	Online, Total, Active int
	Down, Up              string
	Rows                  []lane
}

func readings() metrics {
	mu.Lock()
	defer mu.Unlock()
	lang := currentLanguage()
	var data metrics
	var rx, tx, peak float64
	if current != nil {
		data.Total = len(current.workers)
		data.Online = current.online()
		for _, w := range current.workers {
			if w.ready && w.stats != nil {
				peak = max(peak, w.stats.rx)
			}
		}
		for i, w := range current.workers {
			row := lane{ID: i + 1, Online: w.ready, Active: w.active, Retries: w.retries, State: "连接中", Down: "—", Up: "—", Delay: "—"}
			data.Active += w.active
			switch {
			case w.ready && w.stats != nil:
				m := w.stats
				row.State = "在线"
				row.Down = rate(m.rx)
				row.Up = rate(m.tx)
				if peak > 0 {
					row.Load = int(math.Round(100 * m.rx / peak))
				}
				if m.latency > 0 && time.Since(m.lastDelay) < 90*time.Second {
					row.Delay = fmt.Sprintf("%.0f ms", m.latency)
				}
				rx += m.rx
				tx += m.tx
			case w.blocked:
				row.State = "检查配置"
			case !w.retryAt.IsZero():
				format := "%.0f 秒后重试"
				if lang.Code == "en" {
					format = "Retry in %.0f s"
				}
				row.State = fmt.Sprintf(format, math.Ceil(max(0, time.Until(w.retryAt).Seconds())))
			case w.retries > 0:
				row.State = "重连中"
			}
			row.State = lang.text(row.State)
			data.Rows = append(data.Rows, row)
		}
	}
	data.Down = rate(rx)
	data.Up = rate(tx)
	return data
}
