"""
FarmChain AI Prediction Service
FastAPI microservice for crop price forecasting using trained Random Forest model
"""

from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel, Field, validator
import pickle
import numpy as np
from pathlib import Path
import logging
from datetime import datetime
from typing import Optional

# Configure logging
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

# Initialize FastAPI app
app = FastAPI(
    title="FarmChain AI Prediction Service",
    description="ML-powered crop price forecasting for agricultural supply chain",
    version="1.0.0"
)

# CORS configuration
app.add_middleware(
    CORSMiddleware,
    allow_origins=["http://localhost:5001", "http://localhost:3000"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Global variables for model and encoders
model = None
state_encoder = None
district_encoder = None
market_encoder = None
crop_encoder = None

# Model paths
MODEL_DIR = Path("../AI models")


class PredictionRequest(BaseModel):
    """Request schema for price prediction"""
    state: str = Field(..., description="State name (e.g., Karnataka)")
    district: str = Field(..., description="District name (e.g., Mysuru)")
    market: str = Field(..., description="Market name (e.g., Mysuru)")
    crop: str = Field(..., description="Crop name (e.g., Tomato)")
    year: int = Field(..., ge=2020, le=2030, description="Year (2020-2030)")
    month: int = Field(..., ge=1, le=12, description="Month (1-12)")
    day: int = Field(..., ge=1, le=31, description="Day (1-31)")
    prev_price: float = Field(..., gt=0, description="Previous mandi price (INR)")
    price_change: float = Field(..., description="Price change momentum (INR)")

    @validator('state', 'district', 'market', 'crop')
    def validate_non_empty(cls, v):
        if not v or not v.strip():
            raise ValueError('Field cannot be empty')
        return v.strip()


class PredictionResponse(BaseModel):
    """Response schema for price prediction"""
    predicted_price: float = Field(..., description="Predicted crop price in INR")
    confidence: Optional[str] = Field(None, description="Prediction confidence level")
    metadata: dict = Field(..., description="Prediction metadata for blockchain logging")


def load_models():
    """Load trained ML model and encoders at startup"""
    global model, state_encoder, district_encoder, market_encoder, crop_encoder
    
    try:
        logger.info("🤖 Loading AI models...")
        
        # Load Random Forest model
        model_path = MODEL_DIR / "price_model.pkl"
        with open(model_path, 'rb') as f:
            model = pickle.load(f)
        logger.info(f"✓ Loaded Random Forest model ({model_path.stat().st_size / 1024 / 1024:.1f} MB)")
        
        # Load encoders
        with open(MODEL_DIR / "state_encoder.pkl", 'rb') as f:
            state_encoder = pickle.load(f)
        logger.info(f"✓ Loaded state encoder ({len(state_encoder.classes_)} categories)")
        
        with open(MODEL_DIR / "district_encoder.pkl", 'rb') as f:
            district_encoder = pickle.load(f)
        logger.info(f"✓ Loaded district encoder ({len(district_encoder.classes_)} categories)")
        
        with open(MODEL_DIR / "market_encoder.pkl", 'rb') as f:
            market_encoder = pickle.load(f)
        logger.info(f"✓ Loaded market encoder ({len(market_encoder.classes_)} categories)")
        
        with open(MODEL_DIR / "crop_encoder.pkl", 'rb') as f:
            crop_encoder = pickle.load(f)
        logger.info(f"✓ Loaded crop encoder ({len(crop_encoder.classes_)} categories)")
        
        logger.info("✅ All models loaded successfully!")
        
    except FileNotFoundError as e:
        logger.error(f"❌ Model file not found: {e}")
        raise
    except Exception as e:
        logger.error(f"❌ Error loading models: {e}")
        raise


def encode_categorical(value: str, encoder, field_name: str) -> int:
    """
    Safely encode categorical value using trained encoder
    Returns encoded value or raises HTTPException for unknown categories
    """
    try:
        # Check if value exists in encoder classes
        if value not in encoder.classes_:
            known_values = list(encoder.classes_[:10])  # Show first 10 for reference
            raise HTTPException(
                status_code=400,
                detail={
                    "error": f"Unknown {field_name}: '{value}'",
                    "message": f"The {field_name} '{value}' was not seen during model training",
                    "known_examples": known_values,
                    "total_known": len(encoder.classes_)
                }
            )
        
        # Transform the value
        encoded = encoder.transform([value])[0]
        return int(encoded)
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Error encoding {field_name}: {e}")
        raise HTTPException(status_code=500, detail=f"Encoding error for {field_name}")


@app.on_event("startup")
async def startup_event():
    """Load models when server starts"""
    load_models()


@app.get("/")
async def root():
    """Health check endpoint"""
    return {
        "service": "FarmChain AI Prediction Service",
        "status": "running",
        "model_loaded": model is not None,
        "version": "1.0.0",
        "timestamp": datetime.now().isoformat()
    }


@app.get("/health")
async def health_check():
    """Detailed health check"""
    return {
        "status": "healthy",
        "models": {
            "random_forest": model is not None,
            "state_encoder": state_encoder is not None,
            "district_encoder": district_encoder is not None,
            "market_encoder": market_encoder is not None,
            "crop_encoder": crop_encoder is not None
        },
        "categories": {
            "states": len(state_encoder.classes_) if state_encoder else 0,
            "districts": len(district_encoder.classes_) if district_encoder else 0,
            "markets": len(market_encoder.classes_) if market_encoder else 0,
            "crops": len(crop_encoder.classes_) if crop_encoder else 0
        }
    }


@app.get("/supported-crops")
async def get_supported_crops():
    """Get list of supported crops"""
    if crop_encoder is None:
        raise HTTPException(status_code=503, detail="Model not loaded")
    return {
        "crops": sorted(crop_encoder.classes_.tolist()),
        "count": len(crop_encoder.classes_)
    }


@app.get("/supported-states")
async def get_supported_states():
    """Get list of supported states"""
    if state_encoder is None:
        raise HTTPException(status_code=503, detail="Model not loaded")
    return {
        "states": sorted(state_encoder.classes_.tolist()),
        "count": len(state_encoder.classes_)
    }


@app.post("/predict-price", response_model=PredictionResponse)
async def predict_price(request: PredictionRequest):
    """
    Predict crop price based on input features
    
    This endpoint uses a trained Random Forest model to forecast short-term
    crop prices based on location, crop type, temporal features, and price momentum.
    """
    try:
        # Check if model is loaded
        if model is None:
            raise HTTPException(status_code=503, detail="Model not loaded")
        
        logger.info(f"📊 Prediction request: {request.crop} in {request.district}, {request.state}")
        
        # Encode categorical features
        state_encoded = encode_categorical(request.state, state_encoder, "state")
        district_encoded = encode_categorical(request.district, district_encoder, "district")
        market_encoded = encode_categorical(request.market, market_encoder, "market")
        crop_encoded = encode_categorical(request.crop, crop_encoder, "crop")
        
        # Prepare feature vector
        # Order: [state, district, market, crop, year, month, day, prev_price, price_change]
        features = np.array([[
            state_encoded,
            district_encoded,
            market_encoded,
            crop_encoded,
            request.year,
            request.month,
            request.day,
            request.prev_price,
            request.price_change
        ]])
        
        # Run inference
        predicted_price = model.predict(features)[0]
        
        # Ensure non-negative price
        predicted_price = max(0, float(predicted_price))
        
        # Calculate confidence based on price change magnitude
        price_volatility = abs(request.price_change / request.prev_price) if request.prev_price > 0 else 0
        if price_volatility < 0.05:
            confidence = "high"
        elif price_volatility < 0.15:
            confidence = "medium"
        else:
            confidence = "low"
        
        # Prepare metadata for blockchain logging
        metadata = {
            "crop": request.crop,
            "district": request.district,
            "state": request.state,
            "predicted_price": round(predicted_price, 2),
            "prev_price": request.prev_price,
            "price_change": request.price_change,
            "timestamp": datetime.now().isoformat(),
            "model_version": "1.0.0",
            "confidence": confidence
        }
        
        logger.info(f"✅ Prediction: ₹{predicted_price:.2f} (confidence: {confidence})")
        
        return PredictionResponse(
            predicted_price=round(predicted_price, 2),
            confidence=confidence,
            metadata=metadata
        )
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"❌ Prediction error: {e}")
        raise HTTPException(status_code=500, detail=f"Prediction failed: {str(e)}")


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000, log_level="info")
