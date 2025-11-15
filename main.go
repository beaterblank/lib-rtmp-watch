package main

import (
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// RTMP XML structs
type RTMP struct {
	XMLName           xml.Name `xml:"rtmp"`
	NGINXVersion      string   `xml:"nginx_version"`
	NGINXRTMPVersion  string   `xml:"nginx_rtmp_version"`
	PID               int      `xml:"pid"`
	Uptime            int      `xml:"uptime"`
	BytesIn           int64    `xml:"bytes_in"`
	BytesOut          int64    `xml:"bytes_out"`
	BWIn              int64    `xml:"bw_in"`
	BWOut             int64    `xml:"bw_out"`
	Accepted          int      `xml:"naccepted"`
	ServerApplications []Server `xml:"server>application"`
}

type Server struct {
	Name string `xml:"name"`
	Live []Live `xml:"live"`
	Play []Play `xml:"play"`
}

type Live struct {
	NClients int      `xml:"nclients"`
	Streams  []Stream `xml:"stream"`
}

type Play struct {
	NClients int      `xml:"nclients"`
	Streams  []Stream `xml:"stream"`
}

type Stream struct {
	Name     string `xml:"name"`
	Active   bool   `xml:"active"`
	BytesIn  int64  `xml:"bytes_in"`
	BytesOut int64  `xml:"bytes_out"`
	BWIn     int64  `xml:"bw_in"`
	BWOut    int64  `xml:"bw_out"`
	Meta     Meta   `xml:"meta"`
	Time     int    `xml:"time"`
}

type Meta struct {
	Video Video `xml:"video"`
	Audio Audio `xml:"audio"`
}

type Video struct {
	Codec     string `xml:"codec"`
	Profile   string `xml:"profile"`
	Level     string `xml:"level"`
	Width     int    `xml:"width"`
	Height    int    `xml:"height"`
	FrameRate int    `xml:"frame_rate"`
}

type Audio struct {
	Codec      string `xml:"codec"`
	Profile    string `xml:"profile"`
	SampleRate int    `xml:"sample_rate"`
	Channels   int    `xml:"channels"`
}

// Format bytes
func formatSize(size int64) string {
	if size >= 1<<30 {
		return fmt.Sprintf("%.2fG", float64(size)/(1<<30))
	} else if size >= 1<<20 {
		return fmt.Sprintf("%.2fM", float64(size)/(1<<20))
	} else if size >= 1<<10 {
		return fmt.Sprintf("%.2fK", float64(size)/(1<<10))
	}
	return fmt.Sprintf("%dB", size)
}

// Format uptime
func formatTime(ms int) string {
	s := ms / 1000
	d := s / 86400
	h := (s % 86400) / 3600
	m := (s % 3600) / 60
	sec := s % 60
	uptime := ""
	if d > 0 {
		uptime += fmt.Sprintf("%dd", d)
	}
	if h > 0 {
		uptime += fmt.Sprintf("%dh", h)
	}
	if m > 0 {
		uptime += fmt.Sprintf("%dm", m)
	}
	uptime += fmt.Sprintf("%ds", sec)
	return uptime
}

// Fetch XML from RTMP stat URL
func fetchRTMP() (*RTMP, error) {
	resp, err := http.Get("http://localhost:8080/stat")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var rtmp RTMP
	if err := xml.Unmarshal(data, &rtmp); err != nil {
		return nil, err
	}
	return &rtmp, nil
}

func main() {
	app := tview.NewApplication()
	table := tview.NewTable().
		SetFixed(1, 0).
		SetSelectable(true, false)

	headers := []string{
		"Stream", "#Clients", "Video", "Audio",
		"Bytes In", "Bytes Out", "BW In", "BW Out", "State", "Uptime",
	}

	for col, text := range headers {
		table.SetCell(0, col, tview.NewTableCell(text).
			SetStyle(tcell.StyleDefault.Bold(true)))
	}

	update := func() {
		table.Clear()
		for col, text := range headers {
			table.SetCell(0, col, tview.NewTableCell(text).
				SetStyle(tcell.StyleDefault.Bold(true)))
		}

		rtmp, err := fetchRTMP()
		if err != nil {
			table.SetCell(1, 0, tview.NewTableCell(fmt.Sprintf("Error: %v", err)))
			return
		}

		row := 1
		for _, server := range rtmp.ServerApplications {
			// Live streams
			for _, live := range server.Live {
				for _, stream := range live.Streams {
					state := "idle"
					if stream.Active {
						state = "active"
					}
					table.SetCell(row, 0, tview.NewTableCell(stream.Name))
					table.SetCell(row, 1, tview.NewTableCell(fmt.Sprintf("%d", live.NClients)))
					table.SetCell(row, 2, tview.NewTableCell(fmt.Sprintf("%s %dx%d@%dfps",
						stream.Meta.Video.Codec,
						stream.Meta.Video.Width,
						stream.Meta.Video.Height,
						stream.Meta.Video.FrameRate)))
					table.SetCell(row, 3, tview.NewTableCell(fmt.Sprintf("%s %dch %dHz",
						stream.Meta.Audio.Codec,
						stream.Meta.Audio.Channels,
						stream.Meta.Audio.SampleRate)))
					table.SetCell(row, 4, tview.NewTableCell(formatSize(stream.BytesIn)))
					table.SetCell(row, 5, tview.NewTableCell(formatSize(stream.BytesOut)))
					table.SetCell(row, 6, tview.NewTableCell(formatSize(stream.BWIn)))
					table.SetCell(row, 7, tview.NewTableCell(formatSize(stream.BWOut)))
					table.SetCell(row, 8, tview.NewTableCell(state))
					table.SetCell(row, 9, tview.NewTableCell(formatTime(stream.Time)))
					row++
				}
			}
			// VOD streams
			for _, play := range server.Play {
				for _, stream := range play.Streams {
					state := "idle"
					if stream.Active {
						state = "active"
					}
					table.SetCell(row, 0, tview.NewTableCell(stream.Name + " [VOD]"))
					table.SetCell(row, 1, tview.NewTableCell(fmt.Sprintf("%d", play.NClients)))
					table.SetCell(row, 2, tview.NewTableCell(fmt.Sprintf("%s %dx%d@%dfps",
						stream.Meta.Video.Codec,
						stream.Meta.Video.Width,
						stream.Meta.Video.Height,
						stream.Meta.Video.FrameRate)))
					table.SetCell(row, 3, tview.NewTableCell(fmt.Sprintf("%s %dch %dHz",
						stream.Meta.Audio.Codec,
						stream.Meta.Audio.Channels,
						stream.Meta.Audio.SampleRate)))
					table.SetCell(row, 4, tview.NewTableCell(formatSize(stream.BytesIn)))
					table.SetCell(row, 5, tview.NewTableCell(formatSize(stream.BytesOut)))
					table.SetCell(row, 6, tview.NewTableCell(formatSize(stream.BWIn)))
					table.SetCell(row, 7, tview.NewTableCell(formatSize(stream.BWOut)))
					table.SetCell(row, 8, tview.NewTableCell(state))
					table.SetCell(row, 9, tview.NewTableCell(formatTime(stream.Time)))
					row++
				}
			}
		}

		// Add a summary row at top
		table.SetCell(1, 0, tview.NewTableCell(fmt.Sprintf("Accepted: %d", rtmp.Accepted)).
			SetStyle(tcell.StyleDefault.Bold(true)))
		table.SetCell(1, 4, tview.NewTableCell(fmt.Sprintf("Bytes In: %s", formatSize(rtmp.BytesIn))).
			SetStyle(tcell.StyleDefault.Bold(true)))
		table.SetCell(1, 5, tview.NewTableCell(fmt.Sprintf("Bytes Out: %s", formatSize(rtmp.BytesOut))).
			SetStyle(tcell.StyleDefault.Bold(true)))
		table.SetCell(1, 6, tview.NewTableCell(fmt.Sprintf("BW In: %s", formatSize(rtmp.BWIn))).
			SetStyle(tcell.StyleDefault.Bold(true)))
		table.SetCell(1, 7, tview.NewTableCell(fmt.Sprintf("BW Out: %s", formatSize(rtmp.BWOut))).
			SetStyle(tcell.StyleDefault.Bold(true)))
		table.SetCell(1, 9, tview.NewTableCell(fmt.Sprintf("Uptime: %s", formatTime(rtmp.Uptime*1000))).
			SetStyle(tcell.StyleDefault.Bold(true)))
	}

	go func() {
		for {
			update()
			time.Sleep(time.Second)
			app.Draw()
		}
	}()

	if err := app.SetRoot(table, true).Run(); err != nil {
		log.Fatal(err)
	}
}

