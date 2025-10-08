# Observer em Go (versão simples)

Este projeto é um exemplo bem didático. Pense assim:

- "Publisher" = Anunciador (quem avisa)
- "Observer" = Ouvinte (quem escuta)
- "Event" = Aviso (a mensagem)

O Anunciador manda um aviso. Vários Ouvintes recebem esse aviso e mostram na tela.

## Como rodar

```bash
go run .
```

## O que você vai ver

- Mensagens como: "Nova mensagem #1", "Nova mensagem #2"...
- Vários Ouvintes (A, B, C) recebendo as mesmas mensagens ao mesmo tempo
- Adicionando um novo Ouvinte durante a execução
- Removendo um Ouvinte durante a execução

Exemplo (parecido com o que sai):

- Anunciador envia: "Nova mensagem #1"
- Ouvinte A recebe e imprime
- Ouvinte B recebe e imprime
- Depois adicionamos o Ouvinte C e ele começa a receber também
- Removemos o Ouvinte B e ele para de receber

## Como funciona (bem simples)

1) Criamos o Anunciador.
2) Adicionamos Ouvintes com `Subscribe` (cada um ganha um "canal" por onde chegam os avisos).
3) O Anunciador usa `Publish` para enviar o aviso a todos os Ouvintes ativos.
4) Cada Ouvinte roda em paralelo (goroutine) e imprime o que recebe.
5) Para remover, chamamos a função de cancelamento que veio do `Subscribe`.

## Onde olhar no código

- `main.go`
  - `Subscribe` (adiciona um Ouvinte)
  - `Publish` (envia o aviso para todos)
  - `runObserver` (faz o Ouvinte escutar e imprimir)

## Por que usar este padrão (o que ele resolve)

- Mantém as partes do sistema separadas: quem anuncia não precisa conhecer os detalhes de quem ouve.
- Permite ter muitos ouvintes ao mesmo tempo sem complicação.
- Fica fácil adicionar ou remover quem escuta em tempo de execução.
- Em Go, usar canais é natural: o Anunciador só "manda" mensagens, e cada Ouvinte lê quando puder, em paralelo (goroutines).

### Exemplos práticos
- Chat: uma nova mensagem chega e todos os participantes recebem.
- Logs: um aviso é enviado e vários destinos gravam (arquivo, console, monitoramento).
- Métricas: um evento ocorre e diferentes coletores registram números.
- Interface (UI): um clique dispara atualizações em diversos componentes.

### Quando usar
- Quando uma mesma informação precisa chegar a vários lugares.
- Quando você quer acoplar pouco: o emissor não deve depender dos receptores.
- Quando você precisa adicionar/remover assinantes sem parar o sistema.

### Quando evitar
- Se só existe um consumidor e sempre será um: pode ser mais simples chamar a função diretamente.
- Se a ordem de processamento é crítica e única: o padrão não garante ordem entre ouvintes.
- Se perder mensagens é inaceitável: então pense em filas/ack/retry (mensageria) ou buffers com controle mais rígido.

Pronto. Rode e observe as mensagens para entender a ideia. Se quiser, abra o `main.go` e leia os comentários curtos no código.
