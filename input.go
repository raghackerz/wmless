package main

import (
	hook "github.com/robotn/gohook"
)

type input struct {
	keyPressed map[rune]bool
}

var inputState = &input{keyPressed: make(map[rune]bool)}

func processInput(e hook.Event) {
	if e.Rawcode < 65 || e.Rawcode > 90 {
		return
	}

	switch e.Kind {
	case hook.KeyDown:
		if inputState.keyPressed[rune(e.Rawcode)] {
			break
		}
		inputState.keyPressed[rune(e.Rawcode)] = true
		if GlobalGameState.mode == GridMode {
			//game.selection += string(rune(e.Rawcode))
		}
	case hook.KeyUp:
		inputState.keyPressed[rune(e.Rawcode)] = false
	}
}

func low() {
	evChan := hook.Start()
	defer hook.End()

	for ev := range evChan {
		if ev.Kind != hook.KeyDown && ev.Kind != hook.KeyUp {
			continue
		}
		processInput(ev)
	}
}

/*func add() {
	fmt.Println("--- Please press ctrl + shift + q to stop hook ---")
	hook.Register(hook.KeyDown, []string{"q", "ctrl", "shift"}, func(e hook.Event) {
		fmt.Println("ctrl-shift-q")
		hook.End()
	})

	fmt.Println("--- Please press r---")
	hook.Register(hook.KeyDown, []string{"r"}, func(e hook.Event) {
		if !keyPressed["r"] {
			input += "r"
		}
		keyPressed["r"] = true
		//fmt.Println("keyDown: ", "r", e)
		fmt.Println("Input: ", input)
	})

	hook.Register(hook.KeyUp, []string{"r"}, func(e hook.Event) {
		keyPressed["r"] = false
		//fmt.Println("keyUp: ", "r", e)
		fmt.Println("Input: ", input)
	})

	s := hook.Start()
	<-hook.Process(s)
}*/
