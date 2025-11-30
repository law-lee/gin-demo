package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.Static("/assets", "D:\\fcproject\\svelte\\svelte-demo\\src")
	router.StaticFS("/more_static", http.Dir("D:\\fcproject\\svelte\\svelte-demo\\static"))
	router.StaticFile("/favicon.ico", "D:\\fcproject\\svelte\\svelte-demo\\static\\favicon.png")

	router.Run()
}
