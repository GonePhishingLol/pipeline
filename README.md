# Polymarket Data Pipeline

A comprehensive Go application for collecting and monitoring Polymarket data, including real-time trade monitoring and historical data analysis.

## 🚀 Features

- **Real-time Trade Monitoring**: Live WebSocket connection to monitor trades over configurable thresholds
- **Historical Data Collection**: Batch collection of closed markets and trade data
- **Multiple Data Sources**: Integration with Polymarket's Gamma API, Data API, and WebSocket streams
- **Database Integration**: Supabase integration for data storage and analysis
- **Trader Analytics**: ELO-based trader ranking and performance analysis

## 📁 Project Structure

```
phishingpipeline/
├── cmd/                          # Executable applications
│   ├── trade_watcher/           # Real-time trade monitoring (trades only)
│   │   └── main.go
│   ├── full_watcher/            # Full real-time monitoring (all topics)
│   │   └── main.go
│   └── webserver/               # Web API server
│       └── main.go
├── api/                         # API clients
│   ├── polymarket.go           # Polymarket API client
│   └── web.go                  # Web API handlers
├── services/                    # Business logic services
│   ├── collector.go            # Data collection service
│   ├── ranking.go              # Trader ranking service
│   └── websocket.go            # WebSocket service
├── models/                      # Data models
│   └── types.go                # Type definitions
├── database/                    # Database layer
│   └── supabase.go             # Supabase client
├── config/                      # Configuration
│   └── config.go               # Config management
├── docs/                        # Documentation
│   └── polymarket_realtime_api.md
└── main.go                     # Main application entry point
```

## 🛠️ Quick Start

### Prerequisites

- Go 1.19 or later
- Supabase account and credentials
- Polymarket API access

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd phishingpipeline
```

2. Install dependencies:
```bash
go mod tidy
```

3. Set up environment variables:
```bash
export SUPABASE_URL="your-supabase-url"
export SUPABASE_ANON_KEY="your-supabase-anon-key"
export SUPABASE_SERVICE_KEY="your-supabase-service-key"
```

### Running Applications

#### Real-time Trade Watcher
Monitor live trades over $5,000:
```bash
go run cmd/trade_watcher/main.go
```

#### Full Real-time Watcher
Monitor all available data streams:
```bash
go run cmd/full_watcher/main.go
```

#### Data Collection
Run historical data collection:
```bash
go run main.go --mode=once
```

#### Continuous Polling
Run continuous data collection:
```bash
go run main.go --mode=poll
```

#### Web Server
Start the web API server:
```bash
go run cmd/webserver/main.go
```

## 📊 Real-time Monitoring

The real-time watchers connect to Polymarket's official WebSocket API and monitor:

- **Trades**: Live trade executions with configurable thresholds
- **Comments**: Real-time comment activity
- **RFQ**: Request for Quote activity
- **Crypto Prices**: Live cryptocurrency price updates
- **CLOB Data**: Central Limit Order Book market data

### Configuration

- **Threshold**: Default $5,000 (configurable)
- **Topics**: All available Polymarket data streams
- **Auto-reconnection**: Automatic reconnection on connection drops
- **Logging**: Console alerts + detailed file logs

## 🔧 API Integration

### Polymarket APIs

- **Gamma API**: Market and event data
- **Data API**: Historical trade data
- **WebSocket API**: Real-time data streams
- **Subgraph**: Blockchain data and resolutions

### Database

- **Supabase**: PostgreSQL database with real-time capabilities
- **Tables**: Events, Markets, Trades, Trader Stats
- **Analytics**: Built-in trader ranking and performance metrics

## 📈 Trader Analytics

The system includes comprehensive trader analytics:

- **ELO Rating**: Skill-based trader ranking
- **Win Rate**: Percentage of profitable trades
- **Volume Analysis**: Trading volume and frequency
- **Performance Tracking**: Historical performance metrics

## 🚨 Monitoring & Alerts

- **Large Trade Alerts**: Real-time notifications for trades over threshold
- **Console Logging**: Live updates with emoji indicators
- **File Logging**: Detailed logs with timestamps
- **Error Handling**: Automatic reconnection and error recovery

## 📚 Documentation

- [Polymarket Real-time API Documentation](docs/polymarket_realtime_api.md)
- Complete API reference and integration guide
- WebSocket message schemas and examples

## 🔒 Security

- Secure WebSocket connections (WSS)
- Environment variable configuration
- No hardcoded credentials
- Rate limiting and connection management

## 🚀 Performance

- Efficient WebSocket connection management
- Batch data processing
- Optimized database queries
- Memory-efficient data structures

## 📝 License

MIT License - see LICENSE file for details

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📞 Support

For questions or issues, please open a GitHub issue or contact the development team.