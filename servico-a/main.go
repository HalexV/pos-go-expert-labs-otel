package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"

	"github.com/HalexV/pos-go-expert-labs-otel-servico-a/configs"
	"github.com/HalexV/pos-go-expert-labs-otel-servico-a/dto"
	"github.com/HalexV/pos-go-expert-labs-otel-servico-a/telemetry"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

func main() {
	ctx := context.Background()

	shutdown := telemetry.Init(ctx, "servico-a")

	defer shutdown()

	configs, err := configs.LoadConfig(".")
	if err != nil {
		panic(err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Post("/", BuscaCepHandler)

	http.ListenAndServe(fmt.Sprintf(":%s", configs.WebServerPort), r)
}

func BuscaCepHandler(w http.ResponseWriter, r *http.Request) {

	tr := otel.Tracer("servico-a")
	ctx, span := tr.Start(r.Context(), "BuscaCepHandler")
	defer span.End()

	var input dto.InputBody
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	re := regexp.MustCompile(`^\d{8}$`)

	if !re.MatchString(input.Cep) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte("invalid zipcode"))
		return
	}

	output, err := BuscaCep(ctx, input.Cep)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(output)
}

func BuscaCep(ctx context.Context, cep string) (*dto.APIOutput, error) {
	configs, err := configs.LoadConfig(".")
	if err != nil {
		panic(err)
	}

	var apiOutput dto.APIOutput

	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://%s/%s", configs.ServiceBHost, cep), nil)
	if err != nil {
		log.Println("Error to create request with context")
		panic(err)
	}

	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New(strconv.Itoa(resp.StatusCode))
	}
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &apiOutput)

	return &apiOutput, nil
}
