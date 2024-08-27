package robot

import (
	"strings"
)

var keybindTable = map[string]string{
	"altgraph": "ralt",
	"control":  "rctrl",

	"audiovolumemute": "audio_mute",
	"audiovolumedown": "audio_vol_down",
	"audiovolumeup":   "audio_vol_up",

	"mediaplaypause":     "audio_pause",
	"mediatrackprevious": "audio_prev",
	"mediatracknext":     "audio_next",

	"numlock": "num_lock",
	"meta":    "menu",
}

var prefixBindTable = map[string]string{
	"arrow":  "",
	"numpad": "num",
}

func parseKeyBind(key string) string {
	key = strings.ToLower(key)

	// Static table
	r, ok := keybindTable[key]
	if ok {
		return r
	}

	// Replace prefix
	for k, v := range prefixBindTable {
		if strings.HasPrefix(key, k) {
			return strings.Replace(key, k, v, 1)
		}
	}

	// No Match
	return key
}
