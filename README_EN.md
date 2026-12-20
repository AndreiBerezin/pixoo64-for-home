<div align="center">

[Русский](README.md) | **English**

# pixoo64-for-home

Shows weather, geomagnetism, moon phases, and a countdown timer on the Divoom Pixoo64 display. Updates every minute. Written in Go, runs via Docker.

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?style=flat-square&logo=docker&logoColor=white)](https://ghcr.io/andreiberezin/pixoo64-for-home)
[![Divoom Pixoo64](https://img.shields.io/badge/Divoom-Pixoo64-FF6B35?style=flat-square)](https://www.divoom.com/products/pixoo-64)

</div>

---

## ✨ Features

<table>
<tr>
<td width="50%" valign="top">🌤️ <b>Current weather</b><br/>Temperature, feels-like, wind speed and direction, weather icon. Always on the top half of the screen.</td>
<td width="50%" valign="top">📅 <b>Daily forecast</b><br/>Morning, daytime, evening, night — icon and temperature. Only shows periods relevant to the current time.</td>
</tr>
<tr>
<td width="50%" valign="top">🧲 <b>Geomagnetism & pressure</b><br/>Hourly charts for multiple days. 🟢 normal, 🟡 deviation, 🔴 bad.</td>
<td width="50%" valign="top">🌙 <b>Sunrise, sunset & moon</b><br/>Sunrise and sunset times. Moon phase icon and lunar day number (0–29).</td>
</tr>
<tr>
<td width="50%" valign="top">⏱️ <b>Timer</b><br/>Countdown on a cron schedule with a progress bar. Beeps every minute.</td>
<td width="50%" valign="top">🔴 <b>ON AIR</b><br/>On-air indicator on the bottom half of the screen during calls. Activated by <b>micwatch</b> when the microphone is in use.</td>
</tr>
<tr>
<td width="50%" valign="top">🔔 <b>Intercom</b><br/>Intercom camera frame while someone is ringing. Optional, via Home Assistant.</td>
</tr>
</table>

---

## 📸 Screenshots

<table>
<tr>
<td width="50%" style="padding: 16px">
Daily forecast<br/><img src="static/readme/extra_weather.png" alt="extra_weather" width="400"/>
</td>
<td width="50%" style="padding: 16px">
Geomagnetism & pressure<br/><img src="static/readme/magnetic_pressure.png" alt="magnetic_pressure" width="400"/>
</td>
</tr>
<tr>
<td width="50%" style="padding: 16px">
Sunrise, sunset & moon<br/><img src="static/readme/sun_moon.png" alt="sun_moon" width="400"/>
</td>
<td width="50%" style="padding: 16px">
Timer<br/><img src="static/readme/timer.png" alt="timer" width="400"/>
</td>
</tr>
<tr>
<td width="50%" style="padding: 16px">
ON AIR<br/><img src="static/readme/on_air.png" alt="on_air" width="400"/>
</td>
<td width="50%" style="padding: 16px">
Intercom<br/><img src="static/readme/doorbell.png" alt="doorbell" width="400"/>
</td>
</tr>
</table>

---

## 🚀 Quick start

```bash
docker run -d \
  --name pixoo64 \
  --restart unless-stopped \
  -p 8080:8080 \
  -e ENV="prod" \
  -e APP_LANG="en" \
  -e PIXOO_ADDRESS="192.168.0.100" \
  -e YANDEX_WEATHER_KEY="your_key" \
  -e LAT="55.751" \
  -e LON="37.618" \
  -e TIMERS='[{"at":"40 8 * * 1-5","notify_duration_min":20}]' \
  ghcr.io/andreiberezin/pixoo64-for-home:latest
```

---

## ⚙️ Configuration

```bash
cp .env.example .env
```

| Variable | Description | Example |
|---|---|---|
| `ENV` | `prod` or `dev` (debug — saves `dev_img.png`, skips device rendering) | `prod` |
| `APP_LANG` | Language for on-screen labels: `ru` or `en` | `ru` |
| `PIXOO_ADDRESS` | IP address of the Pixoo64 on your local network | `192.168.0.100` |
| `LAT` | Latitude | `55.751` |
| `LON` | Longitude | `37.618` |
| `YANDEX_WEATHER_KEY` | Yandex Weather API key | `xxxxxxxx-xxxx-...` |
| `TIMERS` | JSON array of cron-based timers | see below |
| `HA_URL` | Home Assistant address for the intercom (optional) | `http://192.168.0.10:8123` |
| `HA_TOKEN` | Home Assistant long-lived access token (optional) | `eyJhbGciOi...` |

### 🔑 Getting a Yandex Weather API key

1. Register at [yandex.ru/pogoda/b2b/smarthome](https://yandex.ru/pogoda/b2b/smarthome) — phone number required
2. After registration, the API key will be available in your account dashboard
3. Free tier — non-commercial use only, data for today and tomorrow

### 📍 Getting coordinates

Open [Yandex Maps](https://yandex.ru/maps) or [Google Maps](https://maps.google.com) → right-click your location → copy coordinates. Latitude (`LAT`) is the first number, longitude (`LON`) is the second.

> Moscow: `LAT=55.751`, `LON=37.618`

### ⏰ Timers

`TIMERS` is a JSON array. Each object is one timer:

| Field | Type | Description |
|---|---|---|
| `at` | string | Cron expression: minute, hour, day, month, weekday |
| `notify_duration_min` | int | Countdown duration in minutes |

```json
[
  {"at": "40 8 * * 1-5", "notify_duration_min": 20},
  {"at": "0 13 * * 1-5", "notify_duration_min": 30}
]
```

---

## 🎙️ micwatch — microphone indicator (macOS)

`micwatch` is a macOS background agent that monitors the microphone state via CoreAudio and sends HTTP requests to pixoo64-for-home when the mic turns on or off. Useful for showing an "on air" indicator on the display during calls.

**Requirements:** macOS 12.0+

### Installation

```bash
cd micwatch
make install                    # build + copy binary to ~/bin
make start HOST=192.168.0.100   # register as a LaunchAgent
```

`HOST` is the IP address of the machine running pixoo64-for-home. After `make start` the agent starts immediately and launches automatically on every login.

### Manual build

Requires `swiftc` (included with Xcode Command Line Tools):

```bash
xcode-select --install  # if not installed
cd micwatch
make build              # universal binary build/micwatch (arm64 + x86_64)
```

### Management

| Command | Action |
|---|---|
| `make start HOST=...` | Start |
| `make stop` | Stop |
| `make restart HOST=...` | Restart |
| `make status` | Status |
| `make uninstall` | Remove agent and binary |

---

## 🔔 Intercom via Home Assistant (optional)

When someone rings a Dom.ru or Elektronny Gorod intercom, the display shows the intercom camera frame and refreshes it every few seconds while the call lasts. Once the call is answered or rejected the screen returns to normal; if the end-of-call signal gets lost, it returns on its own after a minute.

The call is detected by the [domru-elektronny-gorod](https://github.com/gentslava/domru-elektronny-gorod) Home Assistant integration, and pixoo64-for-home fetches the frame through the Home Assistant API. Without `HA_URL` and `HA_TOKEN` the feature is disabled and everything else works as usual.

1. Install the integration in Home Assistant.
2. Create a long-lived access token: user profile → Security → Long-lived access tokens.
3. Pass `HA_URL` and `HA_TOKEN` to the container.
4. Add the commands and the automation to Home Assistant's `configuration.yaml`. Replace `PIXOO_HOST` with the address where pixoo64-for-home runs and `YOUR_INTERCOM` with your intercom name from Developer tools → States:

```yaml
rest_command:
  pixoo_doorbell_on:
    url: "http://PIXOO_HOST:8080/doorbell/on?camera=camera.YOUR_INTERCOM"
    method: post
  pixoo_doorbell_off:
    url: "http://PIXOO_HOST:8080/doorbell/off"
    method: post

automation pixoo_doorbell:
  - alias: "Intercom: frame on display"
    mode: queued
    triggers:
      - trigger: state
        entity_id: event.YOUR_INTERCOM_doorbell_call
        not_from: [unavailable, unknown]
    actions:
      - choose:
          - conditions: "{{ trigger.to_state.attributes.event_type == 'ring' }}"
            sequence:
              - action: rest_command.pixoo_doorbell_on
          - conditions: "{{ trigger.to_state.attributes.event_type == 'ended' }}"
            sequence:
              - action: rest_command.pixoo_doorbell_off
```

---

## 🛠️ Local development

```bash
ENV=dev go run main.go
```

In `dev` mode the render is saved to `dev_img.png`. Weather data is loaded from a mock file — no Yandex API key needed.

---

<div align="center">

[Divoom API docs](http://doc.divoom-gz.com/web/#/12?page_id=195) · [Open-Meteo](https://open-meteo.com/) · [Yandex Weather for Smart Home](https://yandex.ru/pogoda/b2b/smarthome)

</div>
