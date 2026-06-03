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
	// Limites Geográficos Reais do Gomo das Américas (Esferoide)
	LatNorte      = 83.0
	LatSul        = -56.0
	LonOeste      = -168.0
	LonLeste      = -34.0
	ArquivoEstado = "estado_americas.txt"
	ArquivoCache  = "dados_volumetricos_americas_ontem.json"
	ArquivoSelos  = "selos_emitidos.txt"
)

type Agencia struct {
	Nome string
	URL  string
}

// Estrutura de dados Volumétrica Tridimensional para o Gomo das Américas focada em GDF
type RegistroVolumetricoAmericas struct {
	Hora        string  `json:"hora"` // Janela dinâmica de 24h atrás
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	EixoZ       float64 `json:"eixo_z"`
	AbsorcaoGDF float64 `json:"absorcao_gdf"` // Absorção de Dióxido de Carbono (X)
	EmissaoGDF  float64 `json:"emissao_gdf"`  // Emissão de Dióxido de Carbono (Y)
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
func consultarAgenciaAmericas(agencia Agencia, diaDoFato string, horaDoFato string, r *rand.Rand) error {
	deslocamentoSegundos := (r.Intn(3) - 1) * 5

	fmt.Printf("🌐 [CONFLUÊNCIA AMÉRICAS] Agência: %s\n", agencia.Nome)
	fmt.Printf("⏰ [MECÂNICA] Conexão assíncrona simulada (Lapso: %ds)\n", deslocamentoSegundos)
	fmt.Printf("📡 [API 3D] Espelhando balanço de GDF do dia %s às %s...\n", diaDoFato, horaDoFato)

	// Injeção da hora idêntica à de agora, mas do dia anterior (consolidado)
	exemploDeDados := []RegistroVolumetricoAmericas{
		{
			Hora:        horaDoFato,
			Lat:         -3.4653, // Floresta Amazônica (Brasil)
			Lon:         -62.2159,
			EixoZ:       45.0,
			AbsorcaoGDF: 280.0 + r.Float64(), // Absorção alta (X)
			EmissaoGDF:  20.0 + r.Float64(),  // Emissão (Y)
		},
		{
			Hora:        horaDoFato,
			Lat:         41.8781, // Zona Urbana de Chicago (EUA)
			Lon:         -87.6298,
			EixoZ:       200.0,
			AbsorcaoGDF: 1.0 + r.Float64(),
			EmissaoGDF:  180.0 + r.Float64(), // Emissão alta -> Saldo positivo
		},
		{
			Hora:        horaDoFato,
			Lat:         -23.0000, // Oceano Atlântico (Costa Brasileira)
			Lon:         -42.0000,
			EixoZ:       -300.0,
			AbsorcaoGDF: 50.0 + r.Float64(),
			EmissaoGDF:  5.0 + r.Float64(),
		},
	}

	bytes, _ := json.MarshalIndent(exemploDeDados, "", "  ")
	return os.WriteFile(ArquivoCache, bytes, 0644)
}

func buscarNoArmazenamentoAmericas() ([]RegistroVolumetricoAmericas, error) {
	bytes, err := os.ReadFile(ArquivoCache)
	if err != nil {
		return nil, err
	}
	var todosOsDados []RegistroVolumetricoAmericas
	json.Unmarshal(bytes, &todosOsDados)
	return todosOsDados, nil
}

func main() {
	fmt.Println("--- INICIANDO: ORÁCULO GEOCÓSMICO AMÉRICAS - EXTRAÇÃO DE MÉTRICAS ---")
	fmt.Println("📊 MONITORAMENTO COMPLETO: EMISSÃO, ABSORÇÃO E SALDO DO EFEITO ESTUFA")

	id := carregarUltimoID()
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	agencias := []Agencia{
		{Nome: "NASA (EUA - OCO-2/3)", URL: "https://api.nasa.gov/v3/americas-3d"},
		{Nome: "INPE (Brasil)", URL: "http://api.inpe.br/clima/v3/americas-flux"},
		{Nome: "NOAA (EUA - CarbonTracker)", URL: "https://api.noaa.gov/v3/americas-volume"},
		{Nome: "ESA (União Europeia - Copernicus)", URL: "https://api.copernicus.eu/v3/americas-carbon"},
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
			err := consultarAgenciaAmericas(agenciaDaVez, diaDoFato, horaDoFato, r)
			if err != nil {
				time.Sleep(5 * time.Second)
				continue
			}

			dataUltimaAtualizacao = diaDoFato
			indiceAgencia = (indiceAgencia + 1) % len(agencias)
			fmt.Println("💾 Estrutura volumétrica de GDF das Américas sincronizada localmente.")
		}

		dadosLocais, err := buscarNoArmazenamentoAmericas()
		if err == nil && len(dadosLocais) > 0 {
			pontoAleatorio := dadosLocais[r.Intn(len(dadosLocais))]

			// Extração limpa e cálculo direto do saldo (Emissão - Absorção)
			absorcao := pontoAleatorio.AbsorcaoGDF
			emissao := pontoAleatorio.EmissaoGDF
			saldoEmissao := emissao - absorcao

			var camadaTexto string
			if pontoAleatorio.EixoZ < 0 {
				camadaTexto = "HIDROSFERA"
			} else if pontoAleatorio.EixoZ > 0 {
				camadaTexto = "ATMOSFERA"
			} else {
				camadaTexto = "LITOSFERA"
			}

			// Geração da assinatura para o histórico criptográfico contínuo (Tag GDF-AMERICA)
			stringParaHash := fmt.Sprintf("GDF-AMERICA-%d-%s-%s-[%f,%f,%f]-%.2f-%.2f",
				id, diaDoFato, horaDoFato, pontoAleatorio.Lat, pontoAleatorio.Lon, pontoAleatorio.EixoZ, absorcao, emissao)
			hashObj := sha256.Sum256([]byte(stringParaHash))
			hashValidacao := fmt.Sprintf("%x", hashObj)[:16]

			// EXIBIÇÃO DIRETA: Entrega os três valores estipulados de forma contínua e linear
			fmt.Printf("ID: %05d | %s | HORÁRIO DO FATO (ONTEM): %s %s | COORD: [%.4f, %.4f] | ABSORÇÃO É: %.1f | EMISSÃO É: %.1f | SALDO DE EMISSÃO: %.1f | HASH: %s\n",
				id, camadaTexto, diaDoFato, horaDoFato, pontoAleatorio.Lat, pontoAleatorio.Lon, absorcao, emissao, saldoEmissao, hashValidacao)

			// O ID avança e salva sempre de forma linear e ininterrupta
			salvarID(id + 1)
			id++
		}

		time.Sleep(5 * time.Second)
	}
}
