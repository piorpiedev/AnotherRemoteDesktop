package robot

import (
	"image"
	"rec/utils"
	"strconv"

	"github.com/go-vgo/robotgo"
)

type Action struct {
	Action string `json:"action"`
	State  string `json:"state"`
	Data   string `json:"data"`
}
type CursorPosition struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

var runningMarkPointer *struct{}

func ParseCursorPosition(pos CursorPosition, screenNumber int) image.Point {
	bounds := utils.GetScreenBounds(screenNumber)
	screenSize := bounds.Size()

	//?fmt.Printf("%d: %d [%v] ", screenNumber, bounds.Min.Y, utils.GetDisplayAmount())

	// Scale relative float back to display size (+start)
	return image.Point{
		int(pos.X*float64(screenSize.X)) + bounds.Min.X,
		int(pos.Y*float64(screenSize.Y)) + bounds.Min.Y,
	}
}

func ProcessCursorMovement(pos image.Point) {
	//robotgo.MoveSmooth(pos.X, pos.Y)
	// t1, t2 := robotgo.MoveScale(pos.X, pos.Y)
	// fmt.Printf("%v %d %d\n", pos, t1, t2)

	// robotgo.Move(pos.X, pos.Y)
	MoveCursorSmooth(pos)
}

func getMouseButton(action Action) (int, error) {
	button, err := strconv.Atoi(action.Data)
	if err != nil {
		return 0, err
	}

	return button, nil
}

var mouseButtons = []string{"left", "center", "right"}

func ProcessAction(action Action) error {
	switch action.Action {
	case "click":
		button, err := getMouseButton(action)
		if err != nil {
			return err
		}
		robotgo.Toggle(mouseButtons[button], action.State)

	case "key":
		// Ascii -> ComplexButton or SingleKey
		// Not Ascii -> Other stuff, just type it out

		// Press button
		if utils.IsAscii(action.Data) {
			key := parseKeyBind(action.Data)
			if err := robotgo.KeyToggle(key, action.State); err != nil {
				return err
			}
			return nil
		}

		// Fallback for unicode characters
		if action.State == "down" {
			robotgo.TypeStr(action.Data) // TODO: Find a way to keydown/up the string
			//! Characters like ? not working / being typed
		}

	case "wheel": // This HAS to not be called wheel, or else js goes crazy (it leftclicks when sending the request. No clue why)
		scrolls, err := strconv.Atoi(action.Data) // The "number" of scrolls (usually just 1) is stored in the key field as a string (as for the mouse clicks)
		if err != nil {
			return err
		}

		// Scroll in the given direction
		robotgo.ScrollDir(scrolls, action.State)
	}
	return nil
}

// TODO Change name
func setupPointer() *struct{} {
	runningMarkPointer = new(struct{})
	return runningMarkPointer
}
