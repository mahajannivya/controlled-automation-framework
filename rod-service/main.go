
package main

import (
    "math/rand"
    "time"
    "github.com/go-rod/rod"
)

func humanDelay(min, max int) {
    time.Sleep(time.Millisecond * time.Duration(rand.Intn(max-min)+min))
}

func main() {
    browser := rod.New().MustConnect()
    page := browser.MustPage("http://localhost:8000/index.html")

    page.MustElement("#username").MustClick()
    for _, c := range "student" {
        page.Keyboard.Press(string(c))
        humanDelay(80, 200)
    }

    page.MustElement("#password").MustClick()
    for _, c := range "password" {
        page.Keyboard.Press(string(c))
        humanDelay(80, 200)
    }

    page.MustElement("#loginBtn").MustClick()
    humanDelay(500, 1200)

    page.MustElement("#search").MustInput("test user")
    page.MustElement("#searchBtn").MustClick()

    humanDelay(500, 1000)
    page.MustElement("#message").MustInput("Hello from automation")
    page.MustElement("#sendBtn").MustClick()

    select {}
}
