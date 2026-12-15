/*
  @author: Parth Naik
  HTTP server entrypoint
*/

package main

import (
  "log"
  "net/http"

  "github.com/losthread/vanguard/src/api"
)

func main() {
  server := &http.Server{
    Addr:    ":8000",
    Handler: api.NewHandler(),
  }

  log.Println("Vanguard API running on http://localhost:8000")
  log.Fatal(server.ListenAndServe())
}
