# KRISHI AI Prediction Service

Production-ready FastAPI microservice for crop price forecasting using trained Random Forest model.

## Overview

This service provides real-time crop price predictions based on:
- **733,000+ mandi price records** across India
- **Random Forest ML model** trained on historical data
- **9 input features**: state, district, market, crop, temporal data, price momentum

## Architecture

```
Frontend (Port 3000)
    ↓
Go Backend (Port 5001) → /api/predict-price
    ↓
Python AI Service (Port 8000) → /predict-price
    ↓
Random Forest Model (457 MB)
    ↓
Blockchain Logging
```

## Quick Start

### 1. Install Dependencies

```bash
cd farmchain-ai
pip install -r requirements.txt
```

### 2. Verify Models

Ensure these files exist in `../AI models/`:
- `price_model.pkl` (457 MB)
- `state_encoder.pkl`
- `district_encoder.pkl`
- `market_encoder.pkl`
- `crop_encoder.pkl`

### 3. Start Service

```bash
python main.py
```

Service will start on `http://localhost:8000`

### 4. Test Endpoint

```bash
curl -X POST "http://localhost:8000/predict-price" \
  -H "Content-Type: application/json" \
  -d '{
    "state": "Karnataka",
    "district": "Mysuru",
    "market": "Mysuru",
    "crop": "Tomato",
    "year": 2026,
    "month": 4,
    "day": 1,
    "prev_price": 2200,
    "price_change": 50
  }'
```

Expected response:
```json
{
  "predicted_price": 2350.42,
  "confidence": "high",
  "metadata": {
    "crop": "Tomato",
    "district": "Mysuru",
    "state": "Karnataka",
    "predicted_price": 2350.42,
    "timestamp": "2026-04-02T05:30:00",
    "model_version": "1.0.0",
    "confidence": "high"
  }
}
```

## API Endpoints

### POST /predict-price

Predict crop price based on input features.

**Request Body:**
```json
{
  "state": "string",
  "district": "string", 
  "market": "string",
  "crop": "string",
  "year": 2026,
  "month": 4,
  "day": 1,
  "prev_price": 2200.0,
  "price_change": 50.0
}
```

**Response:**
```json
{
  "predicted_price": 2350.42,
  "confidence": "high",
  "metadata": {...}
}
```

### GET /health

Health check with model status.

### GET /supported-crops

Returns list of all crops supported by the model.

### GET /supported-states

Returns list of all states supported by the model.

### GET /

Root endpoint - service info.

## Features

✅ **Production-Ready**
- Models loaded once at startup (not per request)
- Low-latency inference (<100ms)
- Comprehensive error handling
- Input validation with Pydantic

✅ **Error Handling**
- Unknown category detection
- Empty field validation
- Model loading failure recovery
- Detailed error messages

✅ **Logging**
- Request/response logging
- Model loading status
- Prediction metadata for blockchain

✅ **CORS Enabled**
- Accepts requests from Go backend (5001)
- Accepts requests from frontend (3000)

## Integration with Go Backend

The Go backend proxies requests to this service:

```go
// farmchain-go/handlers/prediction.go
func PredictPrice(c *gin.Context) {
    // Proxy request to Python AI service
    resp, err := http.Post(
        "http://localhost:8000/predict-price",
        "application/json",
        body,
    )
    // Return prediction to frontend
}
```

## Confidence Levels

- **High**: Price volatility < 5%
- **Medium**: Price volatility 5-15%
- **Low**: Price volatility > 15%

## Model Information

- **Algorithm**: Random Forest Regressor
- **Training Data**: 733,000+ mandi price records
- **Model Size**: 457 MB
- **Accuracy**: Trained on historical Indian agricultural data
- **Features**: 9 (4 categorical, 5 numerical)

## Error Handling

### Unknown Category
```json
{
  "detail": {
    "error": "Unknown crop: 'Mango'",
    "message": "The crop 'Mango' was not seen during model training",
    "known_examples": ["Tomato", "Potato", "Onion", ...],
    "total_known": 45
  }
}
```

### Model Not Loaded
```json
{
  "detail": "Model not loaded"
}
```

## Production Deployment

### Option 1: Gunicorn (Recommended)
```bash
pip install gunicorn
gunicorn main:app -w 4 -k uvicorn.workers.UvicornWorker --bind 0.0.0.0:8000
```

### Option 2: Docker
```dockerfile
FROM python:3.10-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt
COPY . .
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
```

## Performance

- **Startup Time**: ~5-10 seconds (model loading)
- **Inference Time**: <100ms per prediction
- **Memory Usage**: ~500 MB (model in memory)
- **Throughput**: 100+ requests/second

## Troubleshooting

### Models not found
```
Error: Model file not found
Solution: Verify AI models directory path is correct
```

### Import errors
```bash
pip install --upgrade -r requirements.txt
```

### Port already in use
```bash
# Change port in main.py or kill existing process
netstat -ano | findstr :8000
taskkill /F /PID <PID>
```

## Next Steps

1. ✅ Start AI service
2. ✅ Integrate with Go backend
3. ✅ Add frontend prediction form
4. ✅ Store predictions on blockchain
5. ✅ Test end-to-end flow

---

**Version**: 1.0.0  
**Service**: FarmChain AI Prediction  
**Port**: 8000  
**Status**: Production Ready
