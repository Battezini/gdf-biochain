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
	// Limites Geográficos Reais do Gomo da África (Esferoide)
	LatNorte      = 37.0
	LatSul        = -35.0
	LonOeste      = -17.0
	LonLeste      = 51.0
	ArquivoEstado = "estado_africa.txt"
	ArquivoCache  = "dados_volumetricos_africa_ontem.json"
	ArquivoSelos  = "selos_emitidos.txt"
)

type Agencia struct {
	Nome string
	URL  string
}

// Estrutura de dados Volumétrica Tridimensional para o Gomo Africano focada em GDF
type RegistroVolumetricoAfrica struct {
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
func consultarAgenciaAfrica(agencia Agencia, diaDoFato string, horaDoFato string, r *rand.Rand) error {
	deslocamentoSegundos := (r.Intn(3) - 1) * 5

	fmt.Printf("🌐 [CONFLUÊNCIA ÁFRICA] Agência: %s\n", agencia.Nome)
	fmt.Printf("⏰ [MECÂNICA] Conexão assíncrona simulada (Lapso: %ds)\n", deslocamentoSegundos)
	fmt.Printf("📡 [API 3D] Espelhando balanço de GDF do dia %s às %s...\n", diaDoFato, horaDoFato)

	// Injeção da hora idêntica à de agora, mas do dia anterior (consolidado)
	exemploDeDados := []RegistroVolumetricoAfrica{
		{
			Hora:        horaDoFato,
			Lat:         24.8864, // Deserto do Saara (Líbia/Egito)
			Lon:         25.1245,
			EixoZ:       0.0,
			AbsorcaoGDF: 0.0,               // Absorção nula no deserto árido (X)
			EmissaoGDF:  4.0 + r.Float64(), // Emissão (Y)
		},
		{
			Hora:        horaDoFato,
			Lat:         -1.2921, // Bacia do Congo (Floresta Tropical)
			Lon:         24.5123,
			EixoZ:       30.0,
			AbsorcaoGDF: 225.0 + r.Float64(),
			EmissaoGDF:  18.0 + r.Float64(),
		},
		{
			Hora:        horaDoFato,
			Lat:         -34.3568, // Oceano Atlântico Sul
			Lon:         18.4720,
			EixoZ:       -250.0,
			AbsorcaoGDF: 70.0 + r.Float64(),
			EmissaoGDF:  5.0 + r.Float64(),
		},
	}

	bytes, _ := json.MarshalIndent(exemploDeDados, "", "  ")
	return os.WriteFile(ArquivoCache, bytes, 0644)
}

func buscarNoArmazenamentoAfrica() ([]RegistroVolumetricoAfrica, error) {
	bytes, err := os.ReadFile(ArquivoCache)
	if err != nil {
		return nil, err
	}
	var todosOsDados []RegistroVolumetricoAfrica
	json.Unmarshal(bytes, &todosOsDados)
	return todosOsDados, nil
}

func main() {
	fmt.Println("--- INICIANDO: ORÁCULO GEOCÓSMICO ÁFRICA - EXTRAÇÃO DE MÉTRICAS ---")
	fmt.Println("📊 MONITORAMENTO COMPLETO: EMISSÃO, ABSORÇÃO E SALDO DO EFEITO ESTUFA")

	id := carregarUltimoID()
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	agencias := []Agencia{
		{Nome: "ESA (União Europeia - Copernicus)", URL: "https://api.copernicus.eu/v3/africa-3d"},
		{Nome: "NASA (EUA - OCO & JPL)", URL: "https://api.nasa.gov/v3/africa-carbon"},
		{Nome: "NOAA (Global Reference Network)", URL: "https://api.noaa.gov/v3/africa-volume"},
		{Nome: "INPE (Brasil - Cooperação Atlântico Sul)", URL: "http://api.inpe.br/clima/v3/africa-flux"},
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
			err := consultarAgenciaAfrica(agenciaDaVez, diaDoFato, horaDoFato, r)
			if err != nil {
				time.Sleep(5 * time.Second)
				continue
			}

			dataUltimaAtualizacao = diaDoFato
			indiceAgencia = (indiceAgencia + 1) % len(agencias)
			fmt.Println("💾 Estrutura volumétrica de GDF da África sincronizada localmente.")
		}

		dadosLocais, err := buscarNoArmazenamentoAfrica()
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

			// Geração da assinatura para o histórico criptográfico contínuo (Tag GDF-AFRICA)
			stringParaHash := fmt.Sprintf("GDF-AFRICA-%d-%s-%s-[%f,%f,%f]-%.2f-%.2f",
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
