package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	TamanhoMaxFila = 5000
	ArquivoSelos   = "selos_mineracao.txt"
)

type Carteira struct {
	UsuarioID        string  `bson:"usuario_id" json:"usuario_id"`
	Lat              string  `bson:"lat" json:"lat"`
	Lng              string  `bson:"lng" json:"lng"`
	Alt              string  `bson:"alt" json:"alt"`
	Prof             string  `bson:"prof" json:"prof"`
	UltimaLeitura    string  `bson:"ultima_leitura_hora" json:"ultima_leitura_hora"`
	AcumuladoEmissao float64 `bson:"acumulado_emissao" json:"acumulado_emissao"`

	// SEPARAÇÃO DOS SALDOS: Caixa de Espera (Fato Consolidado de Ontem) vs Saldo Disponível Comercial
	SaldoPendente    float64 `bson:"saldo_pendente" json:"saldo_pendente"`
	SaldoDisponivel  float64 `bson:"saldo_disponivel" json:"saldo_disponivel"`
	LacreIntegridade string  `bson:"lacre_integrity" json:"lacre_integrity"`
}

type MotorInteligente struct {
	mu               sync.RWMutex
	Ativos           map[string]bool
	FilaJobs         chan string
	ChaveSecreta     string
	ColecaoCarteiras *mongo.Collection
}

var motor *MotorInteligente

func main() {
	fmt.Println("--- INICIANDO: MOTOR CENTRAL ORÁCULO GEOCÓSMICO - BACKEND ---")
	fmt.Println("... SISTEMA DE FLUXO FACTUAL E ESPELHAMENTO DE 24H ATIVO")

	uriBanco := os.Getenv("MONGODB_URI")
	if uriBanco == "" {
		log.Fatal("Por favor, defina a variável de ambiente MONGODB_URI")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uriBanco))
	if err != nil {
		log.Fatal("Erro ao conectar ao MongoDB:", err)
	}
	db := client.Database("minoraculo_prod")

	motor = &MotorInteligente{
		Ativos:           make(map[string]bool),
		FilaJobs:         make(chan string, TamanhoMaxFila),
		ChaveSecreta:     os.Getenv("MINORACULO_SECRET_KEY"),
		ColecaoCarteiras: db.Collection("deposito_carteiras"),
	}

	go loopAutoManutencao()
	go operarioMinerador()

	// Rotas do Sistema do Oráculo Central
	http.HandleFunc("/ligar-minerador", handleLigarMinerador)
	http.HandleFunc("/desligar-minerador", handleDesligarMinerador)
	http.HandleFunc("/consultar-carteira", handleConsultaCarteira)
	http.HandleFunc("/cunhar-saldo", handleCunharSaldo)
	http.HandleFunc("/mercado/vender", handleVenderAtivos)

	fmt.Println("... Servidor iniciado com sucesso. Gateway assíncrono ativo na porta :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// ============================================================================
// 1. MINERAÇÃO: ADICIONA REGISTROS BASEADOS NA JANELA DE 24H ATRÁS (ASSÍNCRONO)
// ============================================================================

func handleLigarMinerador(w http.ResponseWriter, r *http.Request) {
	usuarioID := r.URL.Query().Get("usuario_id")
	lat := r.URL.Query().Get("lat")
	lng := r.URL.Query().Get("lng")
	alt := r.URL.Query().Get("alt")
	prof := r.URL.Query().Get("prof")

	motor.mu.Lock()
	motor.Ativos[usuarioID] = true
	motor.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "MINERADOR_LIGADO",
		"aviso":  "Mineração direcionada à Caixa de Espera com lapso factual de 24h.",
	})

	// Dispara o sinal para a fila processar de forma assíncrona
	motor.FilaJobs <- fmt.Sprintf("%s|%s|%s|%s|%s", usuarioID, lat, lng, alt, prof)
}

func handleDesligarMinerador(w http.ResponseWriter, r *http.Request) {
	usuarioID := r.URL.Query().Get("usuario_id")

	motor.mu.Lock()
	motor.Ativos[usuarioID] = false
	motor.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "MINERADOR_PAUSADO",
	})
}

func loopAutoManutencao() {
	ticker := time.NewTicker(4 * time.Second)
	for range ticker.C {
		motor.mu.RLock()
		for id, ativo := range motor.Ativos {
			if ativo {
				select {
				case motor.FilaJobs <- fmt.Sprintf("%s||||", id):
				default:
				}
			}
		}
		motor.mu.RUnlock()
	}
}

func operarioMinerador() {
	for idComDados := range motor.FilaJobs {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		// Recupere as variáveis passadas no canal
		var usuarioID string
		fmt.Sscanf(idComDados, "%s|", &usuarioID)
		if usuarioID == "" {
			usuarioID = idComDados
		}

		motor.mu.RLock()
		aindaAtivo := motor.Ativos[usuarioID]
		motor.mu.RUnlock()

		if !aindaAtivo {
			cancel()
			continue
		}

		var carteira Carteira
		err := motor.ColecaoCarteiras.FindOne(ctx, bson.M{"usuario_id": usuarioID}).Decode(&carteira)
		if err != nil {
			// Cria uma nova carteira se não existir no MongoDB Atlas
			carteira = Carteira{
				UsuarioID:        usuarioID,
				SaldoPendente:    0.0,
				SaldoDisponivel:  0.0,
				AcumuladoEmissao: 0.0,
			}
		}

		// REGRA DO TIMING DE ESPELHAMENTO: Minerador recua 24h no passado para capturar fatos consolidados
		momentoPassado := time.Now().Add(-24 * time.Hour)
		carimboOntem := momentoPassado.Format(time.RFC3339)

		carteira.UltimaLeitura = carimboOntem
		carteira.SaldoPendente += 5.25
		carteira.AcumuladoEmissao += 12.80 // Simulação da métrica factual de Emissão de CO2 capturada ontem

		// GERAÇÃO DO LACRE DE SEGURANÇA VIA HMAC-SHA256
		mac := hmac.New(sha256.New, []byte(motor.ChaveSecreta))
		dadosParaLacre := fmt.Sprintf("%s-%s-%.3f-%.3f", carteira.UsuarioID, carimboOntem, carteira.SaldoPendente, carteira.SaldoDisponivel)
		mac.Write([]byte(dadosParaLacre))
		carteira.LacreIntegridade = hex.EncodeToString(mac.Sum(nil))

		// Atualiza o cluster na nuvem (MongoDB Atlas)
		_, _ = motor.ColecaoCarteiras.UpdateOne(ctx, bson.M{"usuario_id": usuarioID}, bson.M{
			"$set": bson.M{
				"saldo_pendente":      carteira.SaldoPendente,
				"acumulado_emissao":   carteira.AcumuladoEmissao,
				"ultima_leitura_hora": carteira.UltimaLeitura,
				"lacre_integrity":     carteira.LacreIntegridade,
			},
		}, options.Update().SetUpsert(true))

		// IMPRESSÃO NO TERMINAL CENTRAL (ALINHADA E SEM ERROS DE FORMATO)
		fmt.Printf("[MINERAÇÃO CENTRAL] Usuário: %s | Processando dados de: %s | Incremento na Caixa: 5.25 | LACRE: %s\n",
			carteira.UsuarioID, carimboOntem, carteira.LacreIntegridade[:16])

		// ESPELHAMENTO FÍSICO: Gravação de Auditoria Rigorosa no Arquivo de Texto Local
		f, err := os.OpenFile(ArquivoSelos, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			textoLog := fmt.Sprintf("[MINERAÇÃO CENTRAL] Usuário: %s | Processando dados de: %s | Incremento na Caixa: 5.25 | LACRE: %s\n",
				carteira.UsuarioID, carimboOntem, carteira.LacreIntegridade[:16])
			f.WriteString(textoLog)
			f.Close()
		}

		cancel()
	}
}

// ============================================================================
// 2. VISUALIZAÇÃO: LEITURA EM TEMPO REAL DOS SINAIS DE CO2 DO BANCO
// ============================================================================

func handleConsultaCarteira(w http.ResponseWriter, r *http.Request) {
	usuarioID := r.URL.Query().Get("usuario_id")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var carteira Carteira
	err := motor.ColecaoCarteiras.FindOne(ctx, bson.M{"usuario_id": usuarioID}).Decode(&carteira)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"erro": "Carteira não encontrada"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"usuario_id":            carteira.UsuarioID,
		"caixa_espera_pendente": carteira.SaldoPendente,
		"saldo_disponivel":      carteira.SaldoDisponivel,
		"emissao_co2_medida":    carteira.AcumuladoEmissao,
		"horario_leitura_fato":  carteira.UltimaLeitura,
	})
}

// ============================================================================
// 3. CUNHAGEM: TRANSFERE DA CAIXA DE ESPERA PARA A CARTEIRA COMERCIAL REAL
// ============================================================================

func handleCunharSaldo(w http.ResponseWriter, r *http.Request) {
	usuarioID := r.URL.Query().Get("usuario_id")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var carteira Carteira
	err := motor.ColecaoCarteiras.FindOne(ctx, bson.M{"usuario_id": usuarioID}).Decode(&carteira)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"erro": "Carteira não encontrada"})
		return
	}

	if carteira.SaldoPendente <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"erro": "Caixa de espera vazia para cunhagem."})
		return
	}

	valorACunhar := carteira.SaldoPendente
	novoSaldoDisponivel := carteira.SaldoDisponivel + valorACunhar
	novoSaldoPendente := 0.0

	_, _ = motor.ColecaoCarteiras.UpdateOne(ctx, bson.M{"usuario_id": usuarioID}, bson.M{
		"$set": bson.M{
			"saldo_pendente":   novoSaldoPendente,
			"saldo_disponivel": novoSaldoDisponivel,
		},
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":           "SUCESSO NA CUNHAGEM",
		"valor_cunhado":    valorACunhar,
		"saldo_disponivel": novoSaldoDisponivel,
		"caixa_atual":      novoSaldoPendente,
	})
}

// ============================================================================
// 4. MERCADO: OPERAÇÕES DE LIQUIDAÇÃO BASEADAS NO SALDO DISPONÍVEL
// ============================================================================

func handleVenderAtivos(w http.ResponseWriter, r *http.Request) {
	usuarioID := r.URL.Query().Get("usuario_id")
	qtdStr := r.URL.Query().Get("quantidade")
	qtd, _ := strconv.ParseFloat(qtdStr, 64)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var carteira Carteira
	err := motor.ColecaoCarteiras.FindOne(ctx, bson.M{"usuario_id": usuarioID}).Decode(&carteira)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"erro": "Carteira não encontrada"})
		return
	}

	if carteira.SaldoDisponivel < qtd {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"erro":                   "Saldo disponível insuficiente para venda.",
			"saldo_disponivel_atual": carteira.SaldoDisponivel,
			"saldo_retido_na_caixa":  carteira.SaldoPendente,
		})
		return
	}

	novoSaldoDisponivel := carteira.SaldoDisponivel - qtd
	_, _ = motor.ColecaoCarteiras.UpdateOne(ctx, bson.M{"usuario_id": usuarioID}, bson.M{
		"$set": bson.M{"saldo_disponivel": novoSaldoDisponivel},
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":         "Venda executada com sucesso.",
		"valor_vendido":  qtd,
		"saldo_restante": novoSaldoDisponivel,
	})
}
