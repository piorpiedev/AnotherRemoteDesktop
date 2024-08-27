package robot

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"rec/utils"
	"strconv"
)

func HandleMousePos(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "500 Internal server error", http.StatusInternalServerError)
		return
	}

	var pos CursorPosition
	if err := json.Unmarshal(body, &pos); err != nil {
		http.Error(w, "400 Invalid object", http.StatusBadRequest)
		return
	}

	screenNumber, err := strconv.Atoi(r.PathValue("screen"))
	if err != nil || screenNumber < 0 || screenNumber >= utils.GetDisplayAmount() {
		http.Error(w, "400 Invalid display index", http.StatusBadRequest)
		return
	}

	cursorPos := ParseCursorPosition(pos, screenNumber)
	//?fmt.Println(cursorPos)
	ProcessCursorMovement(cursorPos)
}

func HandleAction(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "500 Internal server error", http.StatusInternalServerError)
		return
	}

	var action Action
	if err := json.Unmarshal(body, &action); err != nil {
		http.Error(w, "400 Invalid object", http.StatusBadRequest)
		return
	}

	fmt.Println(action)
	if err := ProcessAction(action); err != nil { // Yeah, you could remove it, it's more readable this way
		http.Error(w, "400 Invalid object", http.StatusBadRequest)
	}
}
