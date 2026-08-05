# **Stochastic Tradebot**
A trading bot that uses statistical medthods of identifying possible entry and closing positions in the Forex and Gold markets.

A real‑time trading bot control server with a web dashboard, built with the [Echo](https://echo.labstack.com/) framework. It provides HTTP endpoints to manage trade states, update parameters, stream data, and serve a static frontend.

## Features

- WebSocket streaming (`/ws`)
- Server‑Sent Events (SSE) style JSON streaming for trade updates and history
- REST endpoints to:
  - Modify stop‑loss, take‑profit, trade volume, and copy‑trade volume
  - Enable/disable trading operations (buy, sell, open, close, check sweep, check fractals)
  - Adjust stochastic window, pip range, and sweep pips
  - Reset targets, trade state, cancel all orders, and close all positions
- Serves a static frontend from `./frontend/public`

## Getting Started

### Prerequisites

- Go 1.20 or later
- Dependencies managed via Go modules

### Installation

```bash
git clone <repository-url>
cd <project-directory>
go mod tidy
