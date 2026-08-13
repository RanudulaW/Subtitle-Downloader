package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func main() {
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)

	http.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		filmName := r.URL.Query().Get("title")

		if filmName == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Please provide a film name."})
			return
		}

		fmt.Printf("Fetching external API data for: %s\n", filmName)

		safeTitle := url.QueryEscape(filmName)
		targetURL := fmt.Sprintf("https://cineru.lk/wp-admin/admin-ajax.php?action=cineru_search&q=%s&page=1&limit=25", safeTitle)

		// 1. Create a new custom HTTP Request (instead of a basic Get)
		req, err := http.NewRequest("GET", targetURL, nil)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to create request"})
			return
		}

		// 2. Inject ALL of your browser headers to bypass the bot protection
		req.Header.Set("authority", "cineru.lk")
		req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
		req.Header.Set("accept-language", "en-GB,en-US;q=0.9,en;q=0.8,si;q=0.7")

		// The 'cookie' is the most important part here. It contains your 'cf_clearance' token which proves to Cloudflare that you already passed the human check.
		req.Header.Set("cookie", "_jwp=1; s9ifs0idfjlwfie32dekl=0; cf_clearance=tiA20bVPazsHZx1skxs6FqZRiOAljcQ6KWA_rLpRfq8-1784088797-1.2.1.1-VXvUzNaQriQJBt6V4ScFB7jw5C3u915ImyjnI0kJmWOWsB4K220W6EDO5RUWsoQS74_DIcAexkDEcjV6nE.LJc2YN7D.9PFZUFPCXWz02K8KKQvfKo8qzD3kU40fEjuZR.AD0RrhNk.GL3Bv7La61u57Y4RtEFngGS.RpcMYQklI_uc0fPvzhKHtipr9jRbrM8_wWEocY7CtM4reL.lK909ipPSYYHpcvkN3jV0q1In7UkrgQ3udofcRlTd2B3ZNl09IToCVkyI_sMhw45OAhN3auUxJB6OFzEFqT1INvskGU._nRHloIyRmXHPaoda9lp4r_HyaCNsgFyfAysTHVw; _ga=GA1.2.864735812.1783967898; _ga_0S6DVQ9W0M=GS2.1.s1784114255$o4$g0$t1784114255$j60$l0$h0")

		req.Header.Set("sec-ch-ua", `"Not;A=Brand";v="8", "Chromium";v="150", "Google Chrome";v="150"`)
		req.Header.Set("sec-ch-ua-mobile", "?0")
		req.Header.Set("sec-ch-ua-platform", `"Windows"`)
		req.Header.Set("sec-fetch-dest", "document")
		req.Header.Set("sec-fetch-mode", "navigate")
		req.Header.Set("sec-fetch-site", "none")
		req.Header.Set("sec-fetch-user", "?1")
		req.Header.Set("upgrade-insecure-requests", "1")
		req.Header.Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/150.0.0.0 Safari/537.36")

		// 3. Create a client and execute the request
		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to contact external API"})
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to read API response"})
			return
		}

		// 4. Send the successful data back to the frontend
		w.Write(body)
	})

	port := "3000"
	fmt.Printf("Server is running at http://localhost:%s\n", port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Println("Server failed to start:", err)
	}
}
