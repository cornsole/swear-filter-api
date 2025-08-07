package main

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

type User struct {
	Input   string `json:"input"`
	Swear   bool   `json:"swear"`
	Message string `json:"message"`
}

func main() {
	e := echo.New()

	e.GET("/", hello)

	e.GET("/api/:inputText", getAPI)

	e.Logger.Fatal(e.Start(":7600"))
}

func hello(c echo.Context) error {
	return c.String(http.StatusOK, "<strong>Hello, World!</strong>")
}

func getAPI(c echo.Context) error {
	var isSwear bool

	//함수 text로 받아옴
	inputText := c.Param("inputText")
	//result := strings.Trim(inputText, "안녕")
	result := strings.ReplaceAll(inputText, " ", "") //공백제거

	result = strings.ReplaceAll(result, "tlqkf", "*")

	res := &User{
		Input:   inputText,
		Swear:   isSwear,
		Message: result,
	}
	return c.JSON(http.StatusOK, res)

}
