/*
  @author: Parth Naik
  HTTP server entrypoint
*/

package main

import (
  "log"
  "net/http"
  "os"
  "github.com/losthread/vanguard/src/api"
)

func main() {
  port := os.Getenv("PORT")
  if port == "" {
    port = "8000"
  }

  server := &http.Server{
    Addr: ":" + port,
    Handler: api.NewHandler(),
  }

  log.Println("Vanguard API running on http://localhost:" + port)
  log.Fatal(server.ListenAndServe())
}
