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
	// Limites do Gomo da Oceania (Esferoide)
	LatNorte      = -10.0
	LatSul        = -47.0
	LonOeste      = 113.0
	LonLeste      = 154.0
	ArquivoEstado = "estado_oceania.txt"
	ArquivoCache  = "dados_volumetricos_oceania_ontem.json"
	ArquivoSelos  = "selos_emitidos.txt"
)

type Agencia struct {
	Nome string
	URL  string
}

// Registro Tridimensional (Volumétrico) de GDF
type RegistroVolumetricos struct {
	Hora        string  `json:"hora"` // Janela dinâmica de 24h atrás
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	EixoZ       float64 `json:"eixo_z"`       // ALTITUDE (positivo) ou PROFUNDIDADE (negativo)
	AbsorcaoGDF float64 `json:"absorcao_gdf"` // Quantidade absorvida de Dióxido de Carbono (X)
	EmissaoGDF  float64 `json:"emissao_gdf"`  // Quantidade emitida de Dióxido de Carbono (Y)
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

// O simulador de download aceita agora os carimbos dinâmicos do espelhamento temporal
func consultarAgenciaVolumetrica(agencia Agencia, diaDoFato string, horaDoFato string, r *rand.Rand) error {
	deslocamentoSegundos := (r.Intn(3) - 1) * 5

	fmt.Printf("🌐 [CONFLUÊNCIA OCEANIA] Agência: %s\n", agencia.Nome)
	fmt.Printf("⏰ [MECÂNICA] Conexão assíncrona simulada (Lapso: %ds)\n", deslocamentoSegundos)
	fmt.Printf("📡 [API 3D] Espelhando balanço de GDF do dia %s às %s...\n", diaDoFato, horaDoFato)

	// Injeção da hora idêntica à de agora, mas do dia anterior (consolidado)
	exemploDeDados := []RegistroVolumetricos{
		{
			Hora:        horaDoFato,
			Lat:         -32.5000,
			Lon:         152.2000,
			EixoZ:       -120.5,
			AbsorcaoGDF: 3.0 + r.Float64(),  // Absorção (X)
			EmissaoGDF:  10.0 + r.Float64(), // Emissão (Y) -> Saldo positivo
		},
		{
			Hora:        horaDoFato,
			Lat:         -32.5000,
			Lon:         152.2000,
			EixoZ:       -1500.0,
			AbsorcaoGDF: 12.0 + r.Float64(),
			EmissaoGDF:  2.0 + r.Float64(), // Absorção maior -> Saldo negativo
		},
	}

	bytes, _ := json.MarshalIndent(exemploDeDados, "", "  ")
	return os.WriteFile(ArquivoCache, bytes, 0644)
}

func buscarNoArmazenamentoLocal() ([]RegistroVolumetricos, error) {
	bytes, err := os.ReadFile(ArquivoCache)
	if err != nil {
		return nil, err
	}
	var todosOsDados []RegistroVolumetricos
	json.Unmarshal(bytes, &todosOsDados)
	return todosOsDados, nil
}

func main() {
	fmt.Println("--- INICIANDO: ORÁCULO GEOCÓSMICO OCEANIA - EXTRAÇÃO DE MÉTRICAS ---")
	fmt.Println("📊 MONITORAMENTO COMPLETO: EMISSÃO, ABSORÇÃO E SALDO DO EFEITO ESTUFA")

	id := carregarUltimoID()
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	agencias := []Agencia{
		{Nome: "NASA (OCO-3 & Ocean Biology)", URL: "https://api.nasa.gov/v3/carbon-3d"},
		{Nome: "ESA (Copernicus Marine Service - CMEMS)", URL: "https://api.copernicus.eu/marine-3d"},
		{Nome: "NOAA (Global Monitoring Laboratory)", URL: "https://api.noaa.gov/gml/3d"},
		{Nome: "JAXA (Greenhouse Gases Observing Satellite)", URL: "https://global.jaxa.jp/carbon-volume"},
	}

	var dataUltimaAtualizacao string
	indiceAgencia := 0

	for {
		// CAPTURA DO TIMING DE ESPELHAMENTO: Recua exatamente 24 horas no tempo
		momentoPassado := time.Now().Add(-24 * time.Hour)
		diaDoFato := momentoPassado.Format("20060102")  // Dia anterior consolidado
		horaDoFato := momentoPassado.Format("15:04:05") // Mesmo horário de hoje, mas de ontem

		if dataUltimaAtualizacao != diaDoFato {
			agenciaDaVez := agencias[indiceAgencia]
			err := consultarAgenciaVolumetrica(agenciaDaVez, diaDoFato, horaDoFato, r)
			if err != nil {
				time.Sleep(5 * time.Second)
				continue
			}

			dataUltimaAtualizacao = diaDoFato
			indiceAgencia = (indiceAgencia + 1) % len(agencias)
			fmt.Println("💾 Estrutura de GDF da Oceania sincronizada localmente.")
		}

		dadosLocais, err := buscarNoArmazenamentoLocal()
		if err == nil && len(dadosLocais) > 0 {
			pontoAleatorio := dadosLocais[r.Intn(len(dadosLocais))]

			// Extração limpa das métricas factuais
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

			// Geração da assinatura para o histórico criptográfico contínuo (Tag GDF-OCEANIA)
			stringParaHash := fmt.Sprintf("GDF-OCEANIA-%d-%s-%s-[%f,%f,%f]-%.2f-%.2f",
				id, diaDoFato, horaDoFato, pontoAleatorio.Lat, pontoAleatorio.Lon, pontoAleatorio.EixoZ, absorcao, emissao)
			hashObj := sha256.Sum256([]byte(stringParaHash))
			hashValidacao := fmt.Sprintf("%x", hashObj)[:16]

			// EXIBIÇÃO DIRETA: Entrega os três valores estipulados de forma contínua
			fmt.Printf("ID: %05d | %s | HORÁRIO DO FATO (ONTEm): %s %s | COORD: [%.4f, %.4f] | ABSORÇÃO É: %.1f | EMISSÃO É: %.1f | SALDO DE EMISSÃO: %.1f | HASH: %s\n",
				id, camadaTexto, diaDoFato, horaDoFato, pontoAleatorio.Lat, pontoAleatorio.Lon, absorcao, emissao, saldoEmissao, hashValidacao)

			// O ID avança e salva sempre de forma linear e ininterrupta
			salvarID(id + 1)
			id++
		}

		time.Sleep(5 * time.Second)
	}
}
