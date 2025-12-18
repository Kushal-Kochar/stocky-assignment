# Edge Cases and Scaling Considerations

## Edge Cases Handled

### 1. Duplicate Reward Events / Replay Attacks
**Problem**: Same event_id being submitted multiple times could create duplicate rewards.

**Solution**: 
- `event_id` has a UNIQUE constraint in the database
- Before inserting, the system checks for existing event_id
- Returns 409 Conflict if duplicate detected
- Transaction ensures atomicity

**Implementation**: `internal/services/reward_service.go` - CreateReward method checks for duplicates before insertion.

---

### 2. Stock Price API Downtime / Stale Data
**Problem**: External price API might be unavailable or return stale data.

**Solution**:
- Price service uses cached prices with random variation
- If price fetch fails, system logs warning and continues
- Portfolio calculations skip stocks with unavailable prices
- Last known prices stored in `stock_prices` table
- System remains functional even if price updates fail

**Implementation**: 
- `internal/services/price_service.go` - Handles missing prices gracefully
- `internal/services/stats_service.go` - Skips stocks with price errors

---

### 3. Rounding Errors in INR Valuation
**Problem**: Floating-point arithmetic can cause precision loss in financial calculations.

**Solution**:
- Uses PostgreSQL NUMERIC types:
  - Shares: NUMERIC(18, 6) - 6 decimal places
  - INR: NUMERIC(18, 4) - 4 decimal places
- All calculations done in database or using precise decimal types
- No float64 arithmetic for financial values

**Implementation**: Database schema uses NUMERIC types throughout.

---

### 4. Stock Splits, Mergers, or Delisting
**Problem**: Corporate actions can affect share counts and prices.

**Solution**:
- Current implementation tracks shares as-is
- For production, would need:
  - Adjustment table to track splits/mergers
  - Historical price adjustments
  - Share count adjustments based on split ratios
  - Delisting flag in stock_prices table

**Future Enhancement**: Add `stock_adjustments` table with adjustment_type, ratio, effective_date.

---

### 5. Adjustments/Refunds of Previously Given Rewards
**Problem**: Need to reverse or adjust previously awarded rewards.

**Solution**:
- Current: Not implemented (would require additional endpoints)
- Recommended approach:
  - Add `adjustment_type` field to rewards (REWARD, REFUND, ADJUSTMENT)
  - Negative shares for refunds
  - Separate ledger entries for reversals
  - Maintain audit trail

**Future Enhancement**: Add refund/adjustment endpoints with proper ledger reversals.

---

### 6. Concurrent Price Updates
**Problem**: Multiple requests updating prices simultaneously.

**Solution**:
- Price updates run in single background goroutine
- Database UNIQUE constraint on stock_symbol prevents conflicts
- ON CONFLICT DO UPDATE ensures last write wins

**Implementation**: `internal/services/stats_service.go` - UpdateAllPrices uses UPSERT pattern.

---

### 7. Missing Historical Data
**Problem**: User queries historical data before daily valuations are calculated.

**Solution**:
- Historical endpoint only returns data from `daily_valuations` table
- Empty array returned if no historical data exists
- Daily valuations calculated for yesterday (complete day)

**Implementation**: `internal/services/reward_service.go` - GetHistoricalINR only queries daily_valuations.

---

## Scaling Considerations

### Database Scaling

1. **Indexing Strategy**
   - Indexes on frequently queried columns (user_id, rewarded_at, event_id)
   - Composite index on (user_id, valuation_date) for daily valuations
   - Regular index maintenance and query optimization

2. **Partitioning**
   - Partition `rewards` table by date (monthly/quarterly)
   - Partition `daily_valuations` by date
   - Reduces query time for large datasets

3. **Read Replicas**
   - Use read replicas for GET endpoints
   - Write to primary, read from replicas
   - Reduces load on primary database

### Application Scaling

1. **Horizontal Scaling**
   - Stateless API design allows multiple instances
   - Load balancer in front of API servers
   - Shared database connection pool

2. **Caching**
   - Cache stock prices in Redis (TTL: 1 hour)
   - Cache user portfolio stats (TTL: 5 minutes)
   - Reduces database load

3. **Background Jobs**
   - Move price updates to separate worker service
   - Use job queue (RabbitMQ, Kafka) for async processing
   - Separate service for daily valuation calculations

### Performance Optimizations

1. **Database Connection Pooling**
   - Configure appropriate pool size
   - Use connection pooling library
   - Monitor connection usage

2. **Query Optimization**
   - Use EXPLAIN ANALYZE for slow queries
   - Add materialized views for complex aggregations
   - Batch operations where possible

3. **API Response Optimization**
   - Pagination for large result sets
   - Field selection (only return needed fields)
   - Compression for large responses

### Monitoring and Observability

1. **Logging**
   - Structured logging with logrus
   - Log levels: ERROR, WARN, INFO
   - Include request IDs for tracing

2. **Metrics**
   - Request latency
   - Error rates
   - Database query times
   - Price update success rates

3. **Alerting**
   - Database connection failures
   - High error rates
   - Price update failures
   - Slow query alerts

### Security Considerations

1. **Input Validation**
   - Validate all user inputs
   - Sanitize stock symbols
   - Check share amounts are positive

2. **Rate Limiting**
   - Implement rate limiting per user/IP
   - Prevent abuse of reward endpoint
   - Use middleware for rate limiting

3. **Authentication/Authorization**
   - Add JWT authentication
   - User can only access their own data
   - Admin endpoints for system management

### Data Consistency

1. **Transactions**
   - All reward creation in single transaction
   - Ensures atomicity of reward + ledger entries
   - Rollback on any failure

2. **Idempotency**
   - event_id ensures idempotent reward creation
   - Safe to retry failed requests

3. **Eventual Consistency**
   - Price updates eventually consistent
   - Historical data calculated asynchronously
   - Acceptable for reporting use cases

---

## Production Readiness Checklist

- [ ] Add authentication/authorization
- [ ] Implement rate limiting
- [ ] Add comprehensive error handling
- [ ] Set up monitoring and alerting
- [ ] Add database connection pooling
- [ ] Implement caching layer
- [ ] Add request validation middleware
- [ ] Set up CI/CD pipeline
- [ ] Add unit and integration tests
- [ ] Document API with OpenAPI/Swagger
- [ ] Add health check endpoint
- [ ] Implement graceful shutdown (already done)
- [ ] Add request logging middleware
- [ ] Set up backup strategy for database

