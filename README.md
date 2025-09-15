# Polymarket Data Collector

A Go application for collecting, storing, and analyzing Polymarket data to reduce noise and rank traders by performance.

## Features

- **Data Collection**: Fetches events, markets, trades, and resolutions from Polymarket APIs
- **Real-time Processing**: Polls APIs and processes data in real-time
- **Trader Ranking**: Calculates ELO-like scores and win rates for traders
- **Whale Threshold**: Reduces impact of large bets in ranking calculations
- **Supabase Integration**: Stores all data in PostgreSQL via Supabase
- **Batch Processing**: Efficiently handles large volumes of trade data

## Architecture

### Data Sources
1. **Gamma API**: Events and markets metadata
2. **Data API**: Trade data with pagination
3. **Subgraph**: Market resolutions and outcomes

### Database Schema
- `events`: Event metadata (titles, slugs, IDs)
- `markets`: Market data (condition IDs, resolution status)
- `trades`: Individual trade records
- `trader_stats`: Calculated trader performance metrics

### Key Components
- **DataCollector**: Main service for data collection
- **RankingService**: ELO calculation and trader ranking
- **WebSocketClient**: Real-time data streaming (placeholder)
- **SupabaseClient**: Database operations

## Setup

### Prerequisites
- Go 1.21+
- Supabase account and database
- Environment variables configured

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd gonephishing
```

2. Install dependencies:
```bash
go mod tidy
```

3. Configure environment variables:
```bash
cp config.env.example .env
# Edit .env with your Supabase credentials
```

4. Set up Supabase tables (already created according to your schema)

### Configuration

Create a `.env` file with the following variables:

```env
# Supabase Configuration
SUPABASE_URL=your_supabase_url
SUPABASE_ANON_KEY=your_supabase_anon_key
SUPABASE_SERVICE_ROLE_KEY=your_supabase_service_role_key

# Database Configuration
DB_HOST=your_db_host
DB_PORT=5432
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=your_db_name

# Polymarket API Configuration
POLYMARKET_DATA_API_URL=https://data-api.polymarket.com
POLYMARKET_GAMMA_API_URL=https://gamma-api.polymarket.com
POLYMARKET_SUBGRAPH_URL=https://api.thegraph.com/subgraphs/name/polymarket/polymarket

# Application Configuration
POLL_INTERVAL=30s
BATCH_SIZE=100
```

## Usage

### Single Collection Run
```bash
go run main.go -mode=once
```

### Continuous Polling
```bash
go run main.go -mode=poll
```

### Command Line Options
- `-mode`: Collection mode (`once` or `poll`)
- `-help`: Show help information

## Data Collection Process

### 1. Events Collection
- Fetches event metadata from Gamma API
- Stores event titles, slugs, and creation dates
- Updates existing events if they change

### 2. Markets Collection
- Retrieves market data from Gamma API
- Tracks market status (open/closed/resolved)
- Links markets to their parent events

### 3. Trades Collection
- Fetches trade data from Data API
- Processes trades in batches for efficiency
- Stores trade details with timestamps

### 4. Resolution Updates
- Queries subgraph for market resolutions
- Updates market outcome data
- Enables win/loss calculations

### 5. Trader Statistics
- Calculates win rates for each trader
- Computes ELO-like scores based on performance
- Applies whale thresholds to large bets

## Trader Ranking Algorithm

### ELO Calculation
The ELO score combines:
- **Base Score**: 1000 points
- **Win Rate Bonus**: ±500 points based on win rate
- **Stake Bonus**: Logarithmic bonus for trading volume

### Whale Threshold
Large bets are capped to reduce their impact:
- Bets above threshold are treated as threshold size
- Prevents single large trades from dominating rankings
- Maintains fair competition among traders

### Ranking Criteria
Traders can be ranked by:
- **ELO Score**: Overall performance metric
- **Win Rate**: Percentage of winning trades
- **Volume**: Total trading volume

## API Integration

### Polymarket APIs Used

1. **Gamma Events API**
   - Endpoint: `https://gamma-api.polymarket.com/events`
   - Data: Event metadata and status

2. **Gamma Markets API**
   - Endpoint: `https://gamma-api.polymarket.com/markets`
   - Data: Market information and resolution status

3. **Data API Trades**
   - Endpoint: `https://data-api.polymarket.com/trades`
   - Data: Trade records with pagination
   - Filters: By market, user, side

4. **Subgraph**
   - Endpoint: GraphQL endpoint for resolutions
   - Data: Market outcomes and resolution status

### Rate Limiting
- Implements proper delays between API calls
- Batch processing to minimize requests
- Error handling and retry logic

## Database Operations

### Upsert Operations
All data uses upsert patterns to handle duplicates:
- Events: Update on conflict by event_id
- Markets: Update on conflict by condition_id
- Trades: Ignore duplicates based on unique constraints

### Batch Processing
- Trades are inserted in batches for performance
- Configurable batch size via environment variable
- Transaction handling for data consistency

## Real-time Features

### Polling Service
- Configurable polling interval
- Background processing of data collection
- Graceful shutdown handling

### WebSocket Integration
- Placeholder for real-time trade updates
- Would connect to Polymarket WebSocket feeds
- Handles trade updates as they occur

## Performance Considerations

### Optimization Strategies
- Batch database operations
- Efficient API pagination
- Connection pooling for database
- Configurable polling intervals

### Monitoring
- Comprehensive logging throughout
- Error tracking and reporting
- Performance metrics collection

## Development

### Project Structure
```
gonephishing/
├── api/           # Polymarket API clients
├── config/        # Configuration management
├── database/      # Supabase database client
├── models/        # Data models and types
├── services/      # Business logic services
├── main.go        # Application entry point
└── README.md      # This file
```

### Adding New Features
1. Extend models in `models/types.go`
2. Add API methods in `api/polymarket.go`
3. Implement database operations in `database/supabase.go`
4. Create business logic in `services/`

## Troubleshooting

### Common Issues

1. **Database Connection Errors**
   - Verify Supabase credentials
   - Check network connectivity
   - Ensure database is accessible

2. **API Rate Limiting**
   - Increase polling interval
   - Reduce batch size
   - Check API status

3. **Data Quality Issues**
   - Verify API responses
   - Check data validation
   - Review error logs

### Logging
The application provides detailed logging for:
- Data collection progress
- API call results
- Database operations
- Error conditions

## Future Enhancements

- WebSocket real-time streaming
- Advanced analytics and reporting
- Machine learning for noise detection
- Web dashboard for data visualization
- API endpoints for external access

## License

This project is for educational purposes as part of a class project.
