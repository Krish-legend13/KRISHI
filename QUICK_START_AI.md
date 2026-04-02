# 🚀 KRISHI AI - Quick Reference

## One-Line Start
```bash
START_KRISHI_AI.bat
```

## Service URLs
- **Frontend**: http://localhost:3000
- **Go Backend**: http://localhost:5001
- **AI Service**: http://localhost:8000
- **Ganache**: http://localhost:7545

## Quick Test Endpoints
```bash
# AI Health
http://localhost:8000/health

# Supported Crops
http://localhost:8000/supported-crops

# Quick Test (No Auth)
http://localhost:5001/api/ai/test

# API Docs
http://localhost:5001/api/docs
```

## File Locations

### AI Service
- **Service**: `E:\BGS Hackathon\KRISHI-ai\main.py`
- **Launcher**: `E:\BGS Hackathon\KRISHI-ai\start-ai-service.bat`
- **Models**: `E:\BGS Hackathon\AI models\` (5 files, 457 MB total)

### Go Backend
- **Handler**: `E:\BGS Hackathon\KRISHI-go\handlers\prediction.go`
- **Main**: `E:\BGS Hackathon\KRISHI-go\main.go` (updated with AI routes)
- **Executable**: `E:\BGS Hackathon\KRISHI-go\KRISHI-server.exe`

### Frontend
- **Page**: `E:\BGS Hackathon\bc govt frontend\bc govt\prediction.html`
- **Logic**: `E:\BGS Hackathon\bc govt frontend\bc govt\prediction-handler.js`

### Launchers
- **Complete System**: `E:\BGS Hackathon\START_KRISHI_AI.bat`
- **Original Launcher**: `E:\BGS Hackathon\START_KRISHI.bat`

## Sample API Request
```json
POST http://localhost:5001/api/ai/predict-price
Authorization: Bearer <your_jwt_token>
Content-Type: application/json

{
  "state": "Karnataka",
  "district": "Mysuru",
  "market": "Mysuru",
  "crop": "Tomato",
  "year": 2026,
  "month": 4,
  "day": 2,
  "prev_price": 2200,
  "price_change": 50
}
```

## Sample Response
```json
{
  "success": true,
  "predicted_price": 2350.42,
  "confidence": "high",
  "metadata": {
    "crop": "Tomato",
    "district": "Mysuru",
    "state": "Karnataka",
    "predicted_price": 2350.42,
    "prev_price": 2200,
    "price_change": 50,
    "timestamp": "2026-04-02T05:30:00",
    "model_version": "1.0.0",
    "confidence": "high"
  },
  "message": "Predicted price for Tomato: ₹2350.42"
}
```

## Troubleshooting

### AI Service won't start
```bash
cd KRISHI-ai
pip install -r requirements.txt
python main.py
```

### Check if services are running
```bash
netstat -ano | findstr ":8000"  # AI Service
netstat -ano | findstr ":5001"  # Go Backend
netstat -ano | findstr ":3000"  # Frontend
netstat -ano | findstr ":7545"  # Ganache
```

### Stop all services
```bash
# Use menu option 7 in START_KRISHI_AI.bat
# OR manually:
taskkill /F /IM python.exe  # (kills all Python)
taskkill /F /IM KRISHI-server.exe
```

## Hackathon Demo Script

**Setup (1 min)**:
1. Ensure Ganache is running (QUICKSTART)
2. Run `START_KRISHI_AI.bat`
3. Wait for all services to start

**Demo (4 min)**:
1. **Show AI Health** (30s)
   - Open http://localhost:8000/health
   - Show: "40+ crops, 20+ states supported"

2. **Make Prediction** (2 min)
   - Go to http://localhost:3000/prediction.html
   - Login as farmer
   - Select Tomato, Mysuru, Karnataka
   - Previous price: ₹2200, Change: ₹50
   - Click "Predict Price"
   - **Result**: ₹2350 with HIGH confidence

3. **Explain Tech** (1 min)
   - "733,000+ real mandi records"
   - "Random Forest ML model"
   - "<100ms predictions"
   - "Microservice architecture"

4. **Show Integration** (30s)
   - Network tab: Frontend → Go → Python AI
   - Show blockchain-ready metadata
   - Production-ready code

## Key Numbers
- **Model Size**: 457 MB
- **Training Data**: 733,000+ records
- **Inference Time**: <100ms
- **Supported Crops**: 40+
- **Supported States**: 20+
- **Confidence Levels**: High/Medium/Low
- **Services**: 4 (Ganache, AI, Backend, Frontend)
- **Ports**: 7545, 8000, 5001, 3000

## Status
✅ **PRODUCTION READY**
- All services tested
- Integration verified
- Documentation complete
- UI polished
- Ready for demo

---

**Built with**: Python FastAPI + Go + Random Forest ML + Blockchain  
**Time to deploy**: <2 minutes  
**Time to demo**: 5 minutes  
**Wow factor**: 🚀🚀🚀
