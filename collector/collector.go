package collector

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"sync"
	"time"

	"github.com/mitchellkelly/arrissb-exporter/arrissb"
	"github.com/prometheus/client_golang/prometheus"
)

type descriptors struct {
	// health descriptors
	Up *prometheus.Desc
	ScrapeDuration *prometheus.Desc
	// info descriptors
	UptimeSeconds *prometheus.Desc
	ChannelLocked *prometheus.Desc
	ChannelFrequency *prometheus.Desc
	ChannelPower *prometheus.Desc
	UpstreamChannelSymbolRate *prometheus.Desc
	// info descriptors - downstream channel
	DownstreamChannelSNR *prometheus.Desc
	DownstreamChannelCorrectedFrames *prometheus.Desc
	DownstreamChannelUncorrectedFrames *prometheus.Desc
	// events descriptors
	ErrorEventsTotal *prometheus.Desc
}

type Collector struct {
	client arrissb.Client

	descs descriptors
}

func boolToInt(b bool) int {
	var i int

	if b {
		i = 1
	}

	return i
}

func boolToFloat64(b bool) float64 {
	return float64(boolToInt(b))
}

func NewCollector(client arrissb.Client) Collector {
	var namespace = "modem"

	return Collector{
		client: client,

		descs: descriptors{
			Up: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "up"),
				"Exporter health",
				nil,
				nil,
			),
			// health descriptors
			ScrapeDuration: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "scrape_duration_seconds"),
				"Amount of time (in seconds) that it took to scrape the metrics",
				nil,
				nil,
			),
			// info descriptors
			UptimeSeconds: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "uptime_seconds"),
				"Uptime",
				nil,
				nil,
			),
			ChannelLocked: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "channel_locked"),
				"Whether the channel is locked (1) or not (0) with the provider",
				[]string{"channel", "direction"},
				nil,
			),
			ChannelFrequency: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "channel_frequency_mhz"),
				"Channel frequency in MHz",
				[]string{"channel", "direction"},
				nil,
			),
			ChannelPower: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "channel_power_dbmv"),
				"Transmit/receive power per channel (dBmV)",
				[]string{"channel", "direction"},
				nil,
			),
			UpstreamChannelSymbolRate: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "channel_upstream_symbol_rate"),
				"Number of symbol changes that occur per second (kSym/s)",
				[]string{"channel"},
				nil,
			),
			DownstreamChannelSNR: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "channel_downstream_snr_decibel"),
				"Signal to noise ratio (dB)",
				[]string{"channel"},
				nil,
			),
			DownstreamChannelCorrectedFrames: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "channel_downstream_corrected_frames_total"),
				"Count of frames that arrived with errors that could be corrected",
				[]string{"channel"},
				nil,
			),
			DownstreamChannelUncorrectedFrames: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "channel_downstream_uncorrected_frames_total"),
				"Count of frames that arrived with errors that could not be corrected",
				[]string{"channel"},
				nil,
			),
			// events descriptors
			ErrorEventsTotal: prometheus.NewDesc(
				prometheus.BuildFQName(namespace, "", "error_events_total"),
				"Count of error events",
				nil,
				nil,
			),
		},
	}
}

func (self Collector) Describe(ch chan<- *prometheus.Desc) {
	var descsValue = reflect.ValueOf(self.descs)
	// send all of the descriptors through the channel
	for i := range descsValue.NumField() {
		var desc, isDesc = descsValue.Field(i).Interface().(*prometheus.Desc)

		if isDesc && desc != nil {
			ch <- desc
		}
	}
}

func (self Collector) Collect(ch chan<- prometheus.Metric) {
	var ctx, cancel = context.WithTimeout(context.Background(), time.Second * 30)
	defer cancel()

	var scrapeSuccess bool
	var start = time.Now()

	var waitGroup sync.WaitGroup
	waitGroup.Add(3)

	go func() {
		defer waitGroup.Done()

		var info, err = self.client.GetSystemInfo(ctx)
		if err != nil {
			log.Printf("error getting system info: %s\n", err)

			return
		}

		scrapeSuccess = true

		ch <- prometheus.MustNewConstMetric(
			self.descs.UptimeSeconds,
			prometheus.CounterValue,
			float64(info.UpTime / time.Second),
		)
	}()

	go func() {
		defer waitGroup.Done()

		var status, err = self.client.GetStatus(ctx)
		if err != nil {
			log.Printf("error getting system status: %s\n", err)

			return
		}

		scrapeSuccess = true

		// upstream channels
		for _, upstreamChannel := range status.UpstreamChannels {
			var label = fmt.Sprintf("%d", upstreamChannel.Id)
			var direction = "up"

			ch <- prometheus.MustNewConstMetric(
				self.descs.ChannelLocked,
				prometheus.GaugeValue,
				boolToFloat64(upstreamChannel.Locked),
				label,
				direction,
			)
			ch <- prometheus.MustNewConstMetric(
				self.descs.ChannelFrequency,
				prometheus.GaugeValue,
				float64(upstreamChannel.Frequency / 100),
				label,
				direction,
			)
			ch <- prometheus.MustNewConstMetric(
				self.descs.ChannelPower,
				prometheus.GaugeValue,
				float64(upstreamChannel.Power / 100),
				label,
				direction,
			)
			ch <- prometheus.MustNewConstMetric(
				self.descs.UpstreamChannelSymbolRate,
				prometheus.GaugeValue,
				float64(upstreamChannel.SymbolRate),
				label,
				direction,
			)
		}

		// downstream channels
		for _, downstreamChannel := range status.DownstreamChannels {
			var label = fmt.Sprintf("%d", downstreamChannel.Id)
			var direction = "down"

			ch <- prometheus.MustNewConstMetric(
				self.descs.ChannelLocked,
				prometheus.GaugeValue,
				boolToFloat64(downstreamChannel.Locked),
				label,
				direction,
			)
			ch <- prometheus.MustNewConstMetric(
				self.descs.ChannelFrequency,
				prometheus.GaugeValue,
				float64(downstreamChannel.Frequency / 100),
				label,
				direction,
			)
			ch <- prometheus.MustNewConstMetric(
				self.descs.ChannelPower,
				prometheus.GaugeValue,
				float64(downstreamChannel.Power / 100),
				label,
				direction,
			)
			ch <- prometheus.MustNewConstMetric(
				self.descs.DownstreamChannelSNR,
				prometheus.GaugeValue,
				float64(downstreamChannel.SNR),
				label,
				direction,
			)
			ch <- prometheus.MustNewConstMetric(
				self.descs.DownstreamChannelCorrectedFrames,
				prometheus.CounterValue,
				float64(downstreamChannel.Corrected),
				label,
				direction,
			)
			ch <- prometheus.MustNewConstMetric(
				self.descs.DownstreamChannelUncorrectedFrames,
				prometheus.CounterValue,
				float64(downstreamChannel.Uncorrected),
				label,
				direction,
			)
		}
	}()

	go func() {
		defer waitGroup.Done()

		var events, err = self.client.GetEvents(ctx)
		if err != nil {
			log.Printf("error getting system events: %s\n", err)

			return
		}

		scrapeSuccess = true

		ch <- prometheus.MustNewConstMetric(
			self.descs.ErrorEventsTotal,
			prometheus.CounterValue,
			float64(len(events)),
		)
	}()

	waitGroup.Wait()

	ch <- prometheus.MustNewConstMetric(self.descs.Up, prometheus.GaugeValue, boolToFloat64(scrapeSuccess))
	ch <- prometheus.MustNewConstMetric(self.descs.ScrapeDuration, prometheus.GaugeValue, time.Since(start).Seconds())
}
