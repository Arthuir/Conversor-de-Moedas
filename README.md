# 💱 Convert BRL

Uma ferramenta de linha de comando (CLI) escrita em **Go** para converter valores em **Reais (BRL)** para outras moedas, utilizando taxas de câmbio pré-definidas.

> Projeto prático para exercitar conceitos fundamentais de Go: argumentos de linha de comando, `maps`, conversão de tipos, manipulação de strings, condicionais e tratamento de erros.

---

## 📋 Sumário

- [Sobre o projeto](#-sobre-o-projeto)
- [Moedas suportadas](#-moedas-suportadas)
- [Pré-requisitos](#-pré-requisitos)
- [Instalação e Compilação](#-instalação-e-compilação)
- [Como usar](#-como-usar)
- [Exemplos](#-exemplos)
- [Tratamento de erros](#-tratamento-de-erros)
- [Estrutura do projeto](#-estrutura-do-projeto)
- [Conceitos praticados](#-conceitos-praticados)
- [Licença](#-licença)

---

## 🎯 Sobre o projeto

O **Convert BRL** é um utilitário simples e direto: você informa um valor em Reais e a moeda de destino, e o programa retorna o valor convertido com duas casas decimais.

As taxas de câmbio são **pré-definidas** e estão embutidas no código (hardcoded) através de um `map` — portanto **não há chamadas a APIs externas** nem necessidade de conexão com a internet.

---

## 💰 Moedas suportadas

| Código | Moeda             | Taxa (por 1 BRL) |
|--------|-------------------|------------------|
| `USD`  | Dólar Americano   | 0.151            |
| `EUR`  | Euro              | 0.137            |
| `JPY`  | Iene Japonês      | 16.29            |
| `GBP`  | Libra Esterlina   | 0.13             |
| `CHF`  | Franco Suíço      | 0.1402           |
| `AUD`  | Dólar Australiano | 0.2712           |

> **Fonte das taxas:** dados de referência de `2025-04-14`, base `BRL`.

---

## 🔧 Pré-requisitos

Antes de começar, você precisa ter instalado em sua máquina:

- [**Go**](https://go.dev/dl/) versão **1.18** ou superior
- Um terminal (PowerShell, CMD, bash, zsh, etc.)
- Git (opcional, para clonar o repositório)

Para verificar se o Go está instalado, abra o terminal e digite:

```bash
go version