package main

import (
	"fmt"
	"sync"
	"time"
)

// ===============================================
// Observer Pattern em Go usando channels e goroutines
// ===============================================
// Ideia geral:
// - O Publisher (sujeito) mantém uma lista de observers.
// - Observers se registram (subscribe) para receber eventos.
// - Quando um evento ocorre, o Publisher notifica todos, enviando a mensagem via channel.
// - Cada Observer roda em sua própria goroutine e reage de forma independente.
//
// Por que channels/goroutines são naturais para Observer em Go?
// - Channels permitem comunicação segura entre goroutines sem bloqueios manuais complexos.
// - O Publisher apenas "envia" o evento; os Observers "recebem" e processam quando prontos.
// - Isso modela bem a relação de um-para-muitos de notificação.

// Event representa uma mensagem simples enviada pelo Publisher.
type Event struct {
	Message string
	When    time.Time
}

// Observer é uma entidade interessada em receber eventos.
// Aqui, o observer é representado pelo seu canal de entrada (inbox).
type Observer struct {
	ID    string
	Inbox chan Event // canal onde o Publisher entrega os eventos
}

// Publisher mantém o conjunto de observers e envia eventos a todos.
// Ele expõe métodos para adicionar e remover observers dinamicamente.
type Publisher struct {
	mu        sync.RWMutex        // protege o mapa de observers
	observers map[string]Observer // registro de observers por ID
}

// NewPublisher cria um novo Publisher vazio.
func NewPublisher() *Publisher {
	return &Publisher{
		observers: make(map[string]Observer),
	}
}

// Subscribe adiciona um novo observer ao Publisher e retorna uma função para cancelar a inscrição.
func (p *Publisher) Subscribe(id string) (Observer, func()) {
	// Cada observer tem um canal bufferizado para não bloquear facilmente o Publisher.
	inbox := make(chan Event, 8)
	observer := Observer{ID: id, Inbox: inbox}

	p.mu.Lock()
	p.observers[id] = observer
	p.mu.Unlock()

	// Função para remover o observer (unsubscribe).
	cancel := func() {
		p.mu.Lock()
		if obs, ok := p.observers[id]; ok {
			delete(p.observers, id)
			close(obs.Inbox) // fechamos o canal para sinalizar término ao observer
		}
		p.mu.Unlock()
	}

	return observer, cancel
}

// Publish envia um evento a todos os observers atuais.
func (p *Publisher) Publish(ev Event) {
	p.mu.RLock()
	// Copiamos as referências para evitar segurar o lock durante os envios
	// (reduzindo contenção e evitando possíveis deadlocks se observers demorarem).
	snapshot := make([]Observer, 0, len(p.observers))
	for _, obs := range p.observers {
		snapshot = append(snapshot, obs)
	}
	p.mu.RUnlock()

	// Envia o evento para cada observer.
	for _, obs := range snapshot {
		select {
		case obs.Inbox <- ev:
			// enviado com sucesso
		default:
			// se o canal estiver cheio, evitamos bloquear para manter o Publisher responsivo
			// (em um sistema real, poderíamos ter estratégias: descartar, logar, ou bloquear)
			fmt.Printf("[Publisher] Canal do observer %s está cheio. Evento descartado.\n", obs.ID)
		}
	}
}

// runObserver inicia a goroutine que consome eventos do observer.
func runObserver(obs Observer) {
	go func() {
		for ev := range obs.Inbox { // range sobre canal fecha quando Inbox é fechado
			// Simula trabalho independente de cada observer
			fmt.Printf("[Observer %s] Recebeu: %q às %s\n", obs.ID, ev.Message, ev.When.Format(time.RFC3339))
			time.Sleep(150 * time.Millisecond)
		}
		fmt.Printf("[Observer %s] Encerrado (canal fechado).\n", obs.ID)
	}()
}

func main() {
	fmt.Println("=== Observer Pattern com Channels e Goroutines (Go) ===")

	// Cria o Publisher, responsável por notificar múltiplos observers.
	pub := NewPublisher()

	// Adiciona dois observers inicialmentes
	obsA, cancelA := pub.Subscribe("A")
	obsB, cancelB := pub.Subscribe("B")

	// Inicia o processamento assíncrono de cada observer (cada um em sua goroutine).
	runObserver(obsA)
	runObserver(obsB)

	// Publica alguns eventos iniciais
	pub.Publish(Event{Message: "Nova mensagem #1", When: time.Now()})
	pub.Publish(Event{Message: "Nova mensagem #2", When: time.Now()})

	// Demonstra adição dinâmica de um novo observer
	time.Sleep(300 * time.Millisecond)
	obsC, cancelC := pub.Subscribe("C")
	runObserver(obsC)
	fmt.Println("[Main] Observer C adicionado.")

	pub.Publish(Event{Message: "Mensagem após adicionar C", When: time.Now()})

	// Demonstra remoção dinâmica de observers
	time.Sleep(300 * time.Millisecond)
	fmt.Println("[Main] Removendo observer B...")
	cancelB() // fecha canal de B e remove do publisher

	pub.Publish(Event{Message: "Mensagem após remover B", When: time.Now()})

	// Mostra que múltiplos observers reagem simultaneamente
	// (enviamos vários eventos rapidamente)
	for i := 3; i <= 6; i++ {
		pub.Publish(Event{Message: fmt.Sprintf("Nova mensagem #%d", i), When: time.Now()})
	}

	// Remove o observer A também
	time.Sleep(300 * time.Millisecond)
	fmt.Println("[Main] Removendo observer A...")
	cancelA()

	pub.Publish(Event{Message: "Apenas C deve receber esta", When: time.Now()})

	// Limpeza final: remover C
	time.Sleep(300 * time.Millisecond)
	fmt.Println("[Main] Removendo observer C...")
	cancelC()

	// Aguarda um pouco para todas as goroutines imprimirem suas mensagens de encerramento.
	time.Sleep(400 * time.Millisecond)
	fmt.Println("=== Fim da demonstração ===")
}
