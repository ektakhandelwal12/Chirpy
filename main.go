package main

import ("net/http"
    "fmt"
    "sync/atomic"
    "encoding/json"
    "strings"

)   

type apiConfig struct {
    fileserverHits atomic.Int32
}
// middleware: increments count, then calls next handler
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    cfg.fileserverHits.Add(1)
    next.ServeHTTP(w, r)
    })
}
// /metrics handler
func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
    html := fmt.Sprintf(`<html>
    <body>
        <h1>Welcome, Chirpy Admin</h1>
        <p>Chirpy has been visited %d times!</p>
    </body>
    </html>`, cfg.fileserverHits.Load())
	w.Write([]byte(html))
}

// /reset handler
func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
}
type chirpResponse struct {
	Cleaned string `json:"cleaned_body"`
}

func (cfg *apiConfig) handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
    type ChirpRequest struct {
        Body string `json:"body"`
    }
    if r.Method != http.MethodPost {
        w.WriteHeader(http.StatusMethodNotAllowed)
        return
    }
    var chirpReq ChirpRequest
    err := json.NewDecoder(r.Body).Decode(&chirpReq)
    if err != nil || len(chirpReq.Body) == 0 {
        w.WriteHeader(http.StatusBadRequest)
        w.Write([]byte(`{"error":"Something went wrong"}`))
        return
    }
    if len(chirpReq.Body) > 140 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"Chirp is too long"}`))
		return
	}
    // profanity list
	profanities := []string{"kerfuffle", "sharbert", "fornax"}
    fmt.Println("Checking chirp body:",profanities)

    words := strings.Split(chirpReq.Body, " ")
    for i, word := range words {
        for _, bad := range profanities {
            if strings.EqualFold(word, bad) {
                words[i] = "****"
            }
        }
    }
    cleaned := strings.Join(words, " ")
    resp := chirpResponse{
		Cleaned: cleaned,
	}
    jsonResp, _ := json.Marshal(resp)
    w.WriteHeader(http.StatusOK)
	w.Write(jsonResp)
}
func (cfg.apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        w.WriteHeader(http.StatusMethodNotAllowed)
        return
    }
    // Placeholder for user creation logic
    w.WriteHeader(http.StatusCreated)
    w.Write([]byte(`{"message":"User created successfully"}`))
}

func main(){

    cfg := apiConfig{}
    // Create a new ServeMux
    mux := http.NewServeMux()
    // mux.Handle("/app/",http.StripPrefix("/app/",middlewareMetricsInc(http.FileServer(http.Dir(".")))))
    mux.HandleFunc("GET /api/healthz",func(w http.ResponseWriter,req *http.Request){
        w.Header().Set("Content-Type","text/plain; charset=utf-8")
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })
    // File server
    fileServer := http.FileServer(http.Dir("."))
	mux.Handle("/app",
		cfg.middlewareMetricsInc(
			http.StripPrefix("/app/", fileServer),
		),
	)
    mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", cfg.handlerReset)
    mux.HandleFunc("POST /api/validate_chirp", cfg.handlerValidateChirp)
    mux.HandleFunc("POST /api/users")

    // Create the server struct
    server := &http.Server{
        Addr:    ":8080",
        Handler: mux,
    }
    //Start the server
    if err := server.ListenAndServe(); err != nil {
        panic(err)
    }
}