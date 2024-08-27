package robot

import (
	"fmt"
	"image"
	"rec/utils"
	"syscall"
	"time"

	"github.com/go-vgo/robotgo"
)

var (
	user32       = syscall.NewLazyDLL("user32.dll")
	setCursorPos = user32.NewProc("SetCursorPos")
	//pendingStops = []uintptr{}
)

func SetCursorPos(dest image.Point) {
	setCursorPos.Call(uintptr(dest.X), uintptr(dest.Y))
}

// DO NOT DARE TOUCH THE FUNCTION UNDER HERE
// IT WORKED FIRST TIME, AND I GOT NO CLUE WHAT'S UNDER HERE
//
// WHEN I FIRST STARTED WRITING THIS
// ONLY ME AND GOD KNEW WHAT ALL THIS SH*T MEANT
// NOW ONLY GOD KNOWS

// All this, just for interpolation
// It's 6AM. I'm just wasted

const SmoothMovementInto = 4

func moveCursorSmooth(dest, curr, step, sign image.Point, delay time.Duration, markPointer *struct{}) {
	// Wait and check if to abort
	time.After(delay)
	if runningMarkPointer != markPointer {
		fmt.Printf("HEY %p != %p\n", runningMarkPointer, markPointer) //? DEBUG
		return
	}

	// Check if there is anymore to move
	if dest.X-curr.X == 0 && dest.Y-curr.Y == 0 {
		return
	}

	curr = image.Point{
		curr.X + getMovement(curr.X, dest.X, step.X)*sign.X,
		curr.Y + getMovement(curr.Y, dest.Y, step.Y)*sign.Y,
	}

	SetCursorPos(curr)
	moveCursorSmooth(dest, curr, step, sign, delay, markPointer)
}

func getDistance(a, b int) int {
	return utils.Abs(a - b)
}

func getTheoricalMovementsAmount(dest, curr int) int {
	distance := getDistance(dest, curr)
	if distance == 0 {
		return 0
	}

	step := distance / SmoothMovementInto // Distance per move
	if step == 0 {
		return 1 // This could be true, if distance < SmoothMovementInto (the slip above)
	}

	times := distance / step // Times required to move
	return times
}

func getMovement(curr, dest, step int) int {
	return min(utils.Abs(step), utils.Abs(dest-curr))
}

func MoveCursorSmooth(dest image.Point) {
	x, y := robotgo.Location()

	// Get times required for movement PER AXIS
	tx := getTheoricalMovementsAmount(dest.X, x)
	ty := getTheoricalMovementsAmount(dest.Y, y)

	times := min(tx, ty) // We don't care if one of the axis delta is too big, only one needs to be smooth
	if times == 0 {
		return // Already there. No further movement required
	}
	delay := 33 / time.Duration(times) * time.Millisecond

	// Get default movement distance
	step := image.Point{getDistance(dest.X, x) / times, getDistance(dest.Y, y) / times}
	signs := image.Point{utils.GetSign(dest.X - x), utils.GetSign(dest.Y - y)} // Is the movement positive or negative?

	markPointer := setupPointer() // Used to prevent from moving if already received next pos
	go moveCursorSmooth(dest, image.Point{x, y}, step, signs, delay, markPointer)
}
