package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	LatNorte      = 72.0
	LatSul        = 34.0
	LonOeste      = -25.0
	LonLeste      = 40.0
	ArquivoEstado = "estado_europa.txt"
	ArquivoCache  = "dados_volumetricos_europa_ontem.json"
	ArquivoSelos  = "selos_emitidos.txt"
)

type Agencia struct {
	Nome string
	URL  string
}

type RegistroVolumetricoEuropa struct {
	Hora        string  `json:"hora"` // Janela dinâmica de 24h atrás
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	EixoZ       float64 `json:"eixo_z"`
	AbsorcaoGDF float64 `json:"absorcao_gdf"`
	EmissaoGDF  float64 `json:"emissao_gdf"`
}

func carregarUltimoID() int {
	dados, err := os.ReadFile(ArquivoEstado)
	if err != nil {
		return 1
	}
	id, err := strconv.Atoi(strings.TrimSpace(string(dados)))
	if err != nil {
		return 1
	}
	return id
}

func salvarID(id int) {
	_ = os.WriteFile(ArquivoEstado, []byte(strconv.Itoa(id)), 0644)
}

// O simulador de download agora aceita a hora exata da janela de espelhamento
func consultarAgenciaEuropa(agencia Agencia, diaDoFato string, horaDoFato string, r *rand.Rand) error {
	deslocamentoSegundos := (r.Intn(3) - 1) * 5

	fmt.Printf("🌐 [CONFLUÊNCIA EUROPA] Agência: %s\n", agencia.Nome)
	fmt.Printf("⏰ [MECÂNICA] Requisição assíncrona simulada (Lapso: %ds)\n", deslocamentoSegundos)
	fmt.Printf("📡 [API 3D] Espelhando dados dinâmicos do dia %s às %s...\n", diaDoFato, horaDoFato)

	// Os dados agora recebem a hora exata correspondente a 24 horas atrás
	exemploDeDados := []RegistroVolumetricoEuropa{
		{
			Hora:        horaDoFato,
			Lat:         48.8566,
			Lon:         2.3522,
			EixoZ:       350.0,
			AbsorcaoGDF: 3.0 + r.Float64()*2, // Adicionada leve variação para os dados mudarem com o tempo
			EmissaoGDF:  10.0 + r.Float64()*5,
		},
		{
			Hora:        horaDoFato,
			Lat:         60.3928,
			Lon:         5.3242,
			EixoZ:       50.0,
			AbsorcaoGDF: 12.0 + r.Float64()*3,
			EmissaoGDF:  2.0 + r.Float64(),
		},
	}

	bytes, _ := json.MarshalIndent(exemploDeDados, "", "  ")
	return os.WriteFile(ArquivoCache, bytes, 0644)
}

func buscarNoArmazenamentoEuropa() ([]RegistroVolumetricoEuropa, error) {
	bytes, err := os.ReadFile(ArquivoCache)
	if err != nil {
		return nil, err
	}
	var todosOsDados []RegistroVolumetricoEuropa
	json.Unmarshal(bytes, &todosOsDados)
	return todosOsDados, nil
}

func main() {
	fmt.Println("--- INICIANDO: ORÁCULO GEOCÓSMICO EUROPA - ESPELHAMENTO 24H ---")

	id := carregarUltimoID()
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	agencias := []Agencia{
		{Nome: "ESA (União Europeia)", URL: "https://api.copernicus.eu/v3/europe-flux"},
		{Nome: "NASA (EUA)", URL: "https://api.nasa.gov/v3/europe-3d"},
	}

	var dataUltimaAtualizacao string
	indiceAgencia := 0

	for {
		// CAPTURA DO HORÁRIO: Pega o momento exato de agora e subtrai 24 horas
		momentoPassado := time.Now().Add(-24 * time.Hour)
		diaDoFato := momentoPassado.Format("20060102")  // Dia de ontem formatted
		horaDoFato := momentoPassado.Format("15:04:05") // Hora idêntica à de agora, mas de ontem

		// Atualiza o arquivo de cache enviando a hora do espelhamento
		if dataUltimaAtualizacao != diaDoFato {
			agenciaDaVez := agencias[indiceAgencia]
			err := consultarAgenciaEuropa(agenciaDaVez, diaDoFato, horaDoFato, r)
			if err != nil {
				time.Sleep(5 * time.Second)
				continue
			}
			dataUltimaAtualizacao = diaDoFato
			indiceAgencia = (indiceAgencia + 1) % len(agencias)
		}

		dadosLocais, err := buscarNoArmazenamentoEuropa()
		if err == nil && len(dadosLocais) > 0 {
			pontoAleatorio := dadosLocais[r.Intn(len(dadosLocais))]

			// Extração dos dados e cálculo do saldo
			absorcao := pontoAleatorio.AbsorcaoGDF
			emissao := pontoAleatorio.EmissaoGDF
			saldoEmissao := emissao - absorcao

			var camadaTexto string
			if pontoAleatorio.EixoZ < 0 {
				camadaTexto = "HIDROSFERA"
			} else if pontoAleatorio.EixoZ > 0 {
				camadaTexto = "ATMOSFERA"
			} else {
				camadaTexto = "CROSTA"
			}

			// Geração da assinatura auditável usando as variáveis temporais dinâmicas de ontem
			stringParaHash := fmt.Sprintf("GDF-EUROPA-%d-%s-%s-[%f,%f]-%.2f-%.2f",
				id, diaDoFato, horaDoFato, pontoAleatorio.Lat, pontoAleatorio.Lon, absorcao, emissao)
			hashObj := sha256.Sum256([]byte(stringParaHash))
			hashValidacao := fmt.Sprintf("%x", hashObj)[:16]

			// EXIBIÇÃO: Entrega a hora exata da consulta atual projetada no dia anterior
			fmt.Printf("ID: %05d | %s | HORÁRIO DO FATO (ONTEm): %s %s | COORD: [%.4f, %.4f] | ABSORÇÃO É: %.1f | EMISSÃO É: %.1f | SALDO DE EMISSÃO: %.1f | HASH: %s\n",
				id, camadaTexto, diaDoFato, horaDoFato, pontoAleatorio.Lat, pontoAleatorio.Lon, absorcao, emissao, saldoEmissao, hashValidacao)

			salvarID(id + 1)
			id++
		}

		// Cadência de 5 segundos para o loop rodar continuamente
		time.Sleep(5 * time.Second)
	}
}
