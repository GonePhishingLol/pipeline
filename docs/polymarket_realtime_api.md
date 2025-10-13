# Polymarket Real-time Data Client Documentation

## Overview

This document outlines the implementation of a real-time trade watcher for Polymarket using their official WebSocket API. The implementation is based on Polymarket's `@polymarket/real-time-data-client` TypeScript library.

**Official Repository**: [https://github.com/Polymarket/real-time-data-client](https://github.com/Polymarket/real-time-data-client)

This Go implementation provides the same functionality as the official TypeScript client but with additional features for monitoring large trades.

## WebSocket Endpoint

- **URL**: `wss://ws-live-data.polymarket.com`
- **Protocol**: WebSocket over WSS (secure)
- **Authentication**: Optional (required for user-specific data)
- **Source**: [Official Polymarket real-time-data-client](https://github.com/Polymarket/real-time-data-client)

## Message Structure

### Subscription Format
```json
{
  "action": "subscribe",
  "subscriptions": [
    {
      "topic": "activity",
      "type": "trades",
      "filters": "optional_filter_string"
    }
  ]
}
```

### Message Response Format
```json
{
  "topic": "activity",
  "type": "trades",
  "payload": {
    // Trade data here
  }
}
```

## Available Topics and Types

Based on the [official Polymarket example](https://github.com/Polymarket/real-time-data-client), here are all available topics:

### 1. Activity Topic
- **Purpose**: Real-time trading activity
- **Types**:
  - `trades` - Live trade executions
  - `orders_matched` - Order matching events
- **Filters**: 
  - `{"event_slug":"string"}` - Filter by event
  - `{"market_slug":"string"}` - Filter by market
- **Authentication**: Not required

### 2. Comments Topic
- **Purpose**: Real-time comment activity
- **Types**:
  - `comment_created` - New comments
  - `comment_removed` - Comment deletions
  - `reaction_created` - New reactions
  - `reaction_removed` - Reaction removals
- **Filters**: `{"parentEntityID":number,"parentEntityType":"Event / Series"}`
- **Authentication**: Not required

### 3. RFQ (Request for Quote) Topic
- **Purpose**: Real-time RFQ activity
- **Types**:
  - `request_created` - New RFQ requests
  - `request_edited` - RFQ modifications
  - `request_canceled` - RFQ cancellations
  - `request_expired` - RFQ expirations
  - `quote_created` - New quotes
  - `quote_edited` - Quote modifications
  - `quote_canceled` - Quote cancellations
  - `quote_expired` - Quote expirations
- **Authentication**: Not required

### 4. Crypto Prices Topic
- **Purpose**: Real-time cryptocurrency price updates
- **Types**:
  - `update` - Price updates
- **Filters**: `{"symbol":"btcusdt"}` (various symbols available)
- **Authentication**: Not required

### 5. Crypto Prices Chainlink Topic
- **Purpose**: Real-time cryptocurrency prices from Chainlink oracles
- **Types**:
  - `update` - Price updates
- **Filters**: `{"symbol":"eth/usd"}` (various symbols available)
- **Authentication**: Not required

### 6. CLOB Market Topic
- **Purpose**: Central Limit Order Book market data
- **Types**:
  - `price_change` - Price change events
  - `agg_orderbook` - Aggregated order book
  - `last_trade_price` - Last trade price updates
  - `tick_size_change` - Tick size changes
  - `market_created` - New market creation
  - `market_resolved` - Market resolution
- **Filters**: `["100","200",...]` (asset IDs - mandatory for some types)
- **Authentication**: Not required

### 7. CLOB User Topic
- **Purpose**: User-specific order and trade data
- **Types**:
  - `order` - Order updates
  - `trade` - User trade updates
- **Authentication**: **Required** (CLOB API credentials)

## Trade Data Schema

When subscribing to `activity/trades`, the payload contains:

```json
{
  "asset": "string",              // ERC1155 token ID
  "bio": "string",                // User bio
  "conditionId": "string",        // Market condition ID
  "eventSlug": "string",          // Event slug
  "icon": "string",               // Market icon URL
  "name": "string",               // User name
  "outcome": "string",            // Human readable outcome
  "outcomeIndex": "integer",      // Outcome index
  "price": "float",               // Trade price
  "profileImage": "string",       // User profile image URL
  "proxyWallet": "string",        // User proxy wallet address
  "pseudonym": "string",          // User pseudonym
  "side": "string",               // BUY/SELL
  "size": "integer",              // Trade size
  "slug": "string",               // Market slug
  "timestamp": "integer",         // Unix timestamp
  "title": "string",              // Event title
  "transactionHash": "string"     // Transaction hash
}
```

## Authentication (CLOB User Data)

For user-specific data, CLOB authentication is required:

```json
{
  "clob_auth": {
    "key": "your_api_key",
    "secret": "your_api_secret", 
    "passphrase": "your_passphrase"
  }
}
```

## Implementation Features

### 1. Real-time Trade Monitoring
- **Topic**: `activity`
- **Type**: `trades`
- **Purpose**: Monitor all live trades on Polymarket
- **Filtering**: Can filter by event or market slug

### 2. Large Trade Detection
- **Threshold**: Configurable (default $5,000)
- **Calculation**: `size * price >= threshold`
- **Alerting**: Console and file logging

### 3. Connection Management
- **Auto-reconnect**: Handles connection drops
- **Ping/Pong**: Keeps connection alive
- **Graceful shutdown**: Clean disconnection

### 4. Logging
- **Console**: Real-time alerts with emojis
- **File**: Detailed trade logs with timestamps
- **Format**: Human-readable with structured data

## Usage Examples

### Basic Trade Monitoring
```go
// Subscribe to all trades
subscription := SubscriptionMessage{
    Subscriptions: []Subscription{
        {
            Topic: "activity",
            Type:  "trades",
        },
    },
}
```

### Filtered Trade Monitoring
```go
// Subscribe to trades for specific market
subscription := SubscriptionMessage{
    Subscriptions: []Subscription{
        {
            Topic:   "activity",
            Type:    "trades",
            Filters: `{"market_slug":"will-bitcoin-reach-100k"}`,
        },
    },
}
```

### User-specific Data (with auth)
```go
// Subscribe to user orders and trades
subscription := SubscriptionMessage{
    Subscriptions: []Subscription{
        {
            Topic: "clob_user",
            Type:  "*",
            Auth: &ClobAuth{
                Key:       "your_key",
                Secret:    "your_secret",
                Passphrase: "your_passphrase",
            },
        },
    },
}
```

## Key Advantages

1. **Real-time**: True real-time data streaming (no polling)
2. **Comprehensive**: Multiple data types available
3. **Filterable**: Can focus on specific markets/events
4. **Reliable**: Built-in reconnection and error handling
5. **Official**: Uses Polymarket's official API

## Limitations

1. **Rate Limits**: Subject to WebSocket connection limits
2. **Authentication**: Required for user-specific data
3. **Filtering**: Some topics require specific filter formats
4. **Connection**: Requires stable WebSocket connection

## Error Handling

- **Connection Drops**: Automatic reconnection with exponential backoff
- **Invalid Messages**: Graceful handling of malformed data
- **Authentication Failures**: Clear error messages for auth issues
- **Rate Limiting**: Respects API limits and implements delays

## Performance Considerations

- **Memory Usage**: Efficient message parsing and processing
- **CPU Usage**: Minimal overhead for message handling
- **Network**: Single WebSocket connection for all data
- **Storage**: Configurable logging levels

## Security

- **WSS**: Secure WebSocket connection
- **Authentication**: Secure credential handling
- **Data Privacy**: No sensitive data stored locally
- **Rate Limiting**: Respects API usage policies

## Future Enhancements

1. **Multiple Thresholds**: Different thresholds for different markets
2. **Advanced Filtering**: More sophisticated trade filtering
3. **Database Integration**: Store trades in database
4. **Notification System**: Email/SMS alerts for large trades
5. **Dashboard**: Web-based monitoring interface
6. **Analytics**: Trade pattern analysis and reporting
