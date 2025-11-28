package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/PuerkitoBio/goquery"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: gamename <appId>")
		os.Exit(1)
	}

	appId := os.Args[1]

	name, err := getSteamGameName(appId)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error retrieving gamename: ", err)
		os.Exit(1)
	} else if name == "" {
		fmt.Printf("App with appId %s not found\n", appId)
		os.Exit(2)
	} else {
		fmt.Println(name)
	}
}

func getSteamGameName(appId string) (string, error) {
	url := fmt.Sprintf("https://store.steampowered.com/app/%s", appId)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.AddCookie(&http.Cookie{
		Name:  "birthtime",
		Value: "0",
	})

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return "", fmt.Errorf("request errored with HTTP code %d", res.StatusCode)
	}
	return parseStorePage(res.Body)
}

func parseStorePage(body io.ReadCloser) (string, error) {
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return "", err
	}

	appName := doc.Find("#appHubAppName").First().Text()
	if appName != "" {
		return appName, nil
	}
	return "", nil
}
