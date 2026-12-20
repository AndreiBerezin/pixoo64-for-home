package state

import (
	"sync/atomic"
	"time"

	"github.com/AndreiBerezin/pixoo64/internal/collector"
	"github.com/AndreiBerezin/pixoo64/internal/collector/types"
	"github.com/AndreiBerezin/pixoo64/internal/doorbell"
	"github.com/AndreiBerezin/pixoo64/internal/pixoo64"
	"github.com/AndreiBerezin/pixoo64/internal/screens"
	"github.com/AndreiBerezin/pixoo64/internal/timer"
	"github.com/AndreiBerezin/pixoo64/pkg/log"
	"go.uber.org/zap"
)

const (
	deviceWidth  = 64
	deviceHeight = 64

	drawInterval         = 1 * time.Minute
	timerDrawInterval    = 20 * time.Second
	doorbellDrawInterval = 1 * time.Second
	timerBeepInterval    = 1 * time.Minute
	errorInterval        = 5 * time.Minute
)

type drawFn func(*types.CollectedData) error

type rotation struct {
	customTopScreens     []drawFn
	customTopIdx         int
	defaultBottomScreens []drawFn
	defaultBottomIdx     int
}

func (r *rotation) nextCustomTop() {
	r.customTopIdx = (r.customTopIdx + 1) % len(r.customTopScreens)
}

func (r *rotation) nextDefaultBottom() {
	r.defaultBottomIdx = (r.defaultBottomIdx + 1) % len(r.defaultBottomScreens)
}

type State struct {
	device       *pixoo64.Pixoo64
	collector    *collector.Collector
	screens      *screens.Screens
	timerManager *timer.Manager
	rotation     rotation
	wake         chan struct{}
	doorbell     *doorbell.Doorbell

	onAir             atomic.Bool
	onAirStartTime    time.Time
	lastTimerBeepTime time.Time
}

func (s *State) SetOnAir(on bool) {
	s.onAir.Store(on)
	if on {
		s.onAirStartTime = time.Now()
	}
	s.wakeUp()
}

func (s *State) SetDoorbell(on bool, camera string) {
	if on {
		s.doorbell.Start(camera, time.Now())
	} else {
		s.doorbell.Stop()
	}
	s.wakeUp()
}

func (s *State) wakeUp() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func New(collector *collector.Collector, timerManager *timer.Manager, doorbell *doorbell.Doorbell) *State {
	sc := screens.New(deviceWidth, deviceHeight)
	return &State{
		device:       pixoo64.New(deviceWidth, deviceHeight),
		collector:    collector,
		screens:      sc,
		timerManager: timerManager,
		doorbell:     doorbell,
		wake:         make(chan struct{}, 1),
		rotation: rotation{
			customTopScreens: []drawFn{
				sc.DrawTopCurrentWeather,
				sc.DrawTopExtraWeater,
			},
			defaultBottomScreens: []drawFn{
				sc.DrawBottomExtraWeater,
				sc.DrawBottomMagneticPressure,
				sc.DrawBottomSunMoon,
			},
		},
	}
}

func (s *State) Start() {
	go func() {
		for {
			if err := s.draw(); err != nil {
				log.Error("failed to draw screen: ", zap.Error(err))
				s.sleep(s.errorRetryInterval())
				continue
			}

			s.sleep(s.nextDrawInterval())
		}
	}()
}

func (s *State) nextDrawInterval() time.Duration {
	if _, isDoorbellActive := s.doorbell.ActiveCamera(time.Now()); isDoorbellActive {
		return doorbellDrawInterval
	}
	if s.timerManager.ActiveTimer() != nil {
		return timerDrawInterval
	}
	return drawInterval
}

// во время звонка не ждем 5 минут после сбоя пиксу, иначе один сбой съест весь звонок
func (s *State) errorRetryInterval() time.Duration {
	if _, isDoorbellActive := s.doorbell.ActiveCamera(time.Now()); isDoorbellActive {
		return doorbellDrawInterval
	}
	return errorInterval
}

func (s *State) sleep(interval time.Duration) {
	select {
	case <-s.wake:
	case <-time.After(interval):
	}
}
