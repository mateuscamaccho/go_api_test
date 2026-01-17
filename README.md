1. Rode o docker compose
```
docker-compose up -d --build
```

2. Instale as dependencias
```
# 1. Inicia o módulo Go
go mod init whatsapp-gateway

# 2. Baixa as bibliotecas necessárias
go get go.mau.fi/whatsmeow
go get github.com/mattn/go-sqlite3
go get github.com/mdp/qrterminal/v3
go get google.golang.org/protobuf/proto

# 3. Executa o programa
go run main.go

```

3. No arquivo `main.go`
```
package main

import (
	"context"
	"encoding/json" // NOVO: Para ler JSON
	"fmt"
	"net/http"      // NOVO: Para criar o servidor Web
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E" // NOVO: Protocolo de mensagens (Substituto do antigo waProto)
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto" // NOVO: Auxiliar para criar ponteiros de string
)

// Variável global para o cliente (para simplificar este exemplo)
var client *whatsmeow.Client

// Estrutura do JSON que vamos receber na API
type MessageRequest struct {
	Number string `json:"number"` // Ex: 5511999999999
	Text   string `json:"text"`   // Ex: Olá mundo
}

// Handler da API: Recebe o JSON e envia a mensagem
func sendMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method!= http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	// 1. Decodifica o JSON recebido
	var req MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err!= nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// 2. Formata o JID (ID do usuário no WhatsApp)
	// O formato deve ser apenas números + @s.whatsapp.net
	targetJID := types.NewJID(req.Number, types.DefaultUserServer)

	// 3. Monta a mensagem usando Protobuf
	msg := &waE2E.Message{
		Conversation: proto.String(req.Text),
	}

	// 4. Envia a mensagem
	// Usamos um contexto com timeout para não travar se a rede cair
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := client.SendMessage(ctx, targetJID, msg)
	if err!= nil {
		http.Error(w, fmt.Sprintf("Erro ao enviar: %v", err), http.StatusInternalServerError)
		return
	}

	// 5. Retorna sucesso com o ID da mensagem
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "enviado",
		"timestamp": resp.Timestamp,
		"id":        resp.ID,
	})
}

func main() {
	// --- (Configuração Igual à anterior) ---
	dbLog := waLog.Stdout("Database", "ERROR", true)
	container, err := sqlstore.New(context.Background(), "sqlite3", "file:store/whatsapp.db?_foreign_keys=on", dbLog)
	if err!= nil {
		panic(err)
	}

	deviceStore, err := container.GetFirstDevice(context.Background())
	if err!= nil {
		panic(err)
	}

	clientLog := waLog.Stdout("Client", "INFO", true)
	client = whatsmeow.NewClient(deviceStore, clientLog) // Atribui à variável global

	// Adiciona um handler simples para logar mensagens recebidas
	client.AddEventHandler(func(evt interface{}) {
		// Handler vazio por enquanto, só para não reclamar
	})

	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(context.Background())
		if err = client.Connect(); err!= nil {
			panic(err)
		}
		for evt := range qrChan {
			if evt.Event == "code" {
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
			}
		}
	} else {
		if err = client.Connect(); err!= nil {
			panic(err)
		}
	}

	// --- NOVO: Iniciando o Servidor API HTTP ---
	// Iniciamos em uma Goroutine para não bloquear o programa
	go func() {
		http.HandleFunc("/send", sendMessageHandler)
		fmt.Println(">> Servidor API rodando na porta 8080 <<")
		if err := http.ListenAndServe(":8080", nil); err!= nil {
			panic(err)
		}
	}()

	// Mantém rodando
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	client.Disconnect()
}
```

4. Para enviar um `POST`
```
# Rota
http://localhost:8080/send

# Payload
{"number": "5511970133902", "text": "Teste via API Go!"}
```