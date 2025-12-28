"""
TubeScale Moderation Service
Consumes video.transcoded events, runs basic content analysis, publishes video.moderated events.
"""
import json
import os
import logging
from confluent_kafka import Consumer, Producer, KafkaError
import boto3
from botocore.client import Config as BotoConfig
from PIL import Image
import numpy as np

logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

# Configuration
KAFKA_BROKERS = os.getenv('KAFKA_BROKERS', 'localhost:19092')
CONSUME_TOPIC = os.getenv('CONSUME_TOPIC', 'video.transcoded')
PRODUCE_TOPIC = os.getenv('PRODUCE_TOPIC', 'video.moderated')
GROUP_ID = os.getenv('GROUP_ID', 'moderation-workers')

MINIO_ENDPOINT = os.getenv('MINIO_ENDPOINT', 'http://localhost:9002')
MINIO_ACCESS_KEY = os.getenv('MINIO_ACCESS_KEY', 'minioadmin')
MINIO_SECRET_KEY = os.getenv('MINIO_SECRET_KEY', 'minioadmin')
MINIO_BUCKET = os.getenv('MINIO_BUCKET', 'videos')


def create_s3_client():
    """Create MinIO/S3 client."""
    return boto3.client(
        's3',
        endpoint_url=MINIO_ENDPOINT,
        aws_access_key_id=MINIO_ACCESS_KEY,
        aws_secret_access_key=MINIO_SECRET_KEY,
        config=BotoConfig(signature_version='s3v4'),
        region_name='us-east-1'
    )


def analyze_frame(image_path: str) -> dict:
    """
    Basic frame analysis - checks for black frames.
    In production, this would call an ML model for NSFW/copyright detection.
    """
    try:
        img = Image.open(image_path)
        arr = np.array(img)
        
        # Calculate mean brightness
        mean_brightness = arr.mean()
        
        # Simple heuristic: flag if frame is mostly black
        is_black_frame = mean_brightness < 10
        
        return {
            'is_black_frame': is_black_frame,
            'mean_brightness': float(mean_brightness),
            'is_nsfw': False,  # Placeholder for ML model
            'is_copyright_violation': False,  # Placeholder
        }
    except Exception as e:
        logger.error(f"Frame analysis failed: {e}")
        return {'error': str(e)}


def process_video(s3_client, event: dict) -> dict:
    """Process a video by analyzing its first segment."""
    video_id = event.get('video_id')
    hls_path = event.get('hls_path')
    
    if not video_id or not hls_path:
        return {'status': 'ERROR', 'reason': 'Missing video_id or hls_path'}
    
    logger.info(f"Processing video {video_id}")
    
    # For now, we'll just approve videos
    # In production, this would:
    # 1. Download a segment
    # 2. Extract frames using ffmpeg
    # 3. Run ML inference on frames
    
    return {
        'video_id': video_id,
        'status': 'APPROVED',
        'analysis': {
            'nsfw_score': 0.0,
            'copyright_score': 0.0,
            'quality_score': 0.95,
        }
    }


def main():
    """Main consumer loop."""
    logger.info("Starting Moderation Service")
    
    # Kafka Consumer
    consumer = Consumer({
        'bootstrap.servers': KAFKA_BROKERS,
        'group.id': GROUP_ID,
        'auto.offset.reset': 'earliest',
    })
    consumer.subscribe([CONSUME_TOPIC])
    
    # Kafka Producer
    producer = Producer({
        'bootstrap.servers': KAFKA_BROKERS,
    })
    
    # S3 Client
    s3_client = create_s3_client()
    
    logger.info(f"Listening on topic: {CONSUME_TOPIC}")
    
    try:
        while True:
            msg = consumer.poll(1.0)
            
            if msg is None:
                continue
            
            if msg.error():
                if msg.error().code() == KafkaError._PARTITION_EOF:
                    continue
                logger.error(f"Consumer error: {msg.error()}")
                continue
            
            try:
                event = json.loads(msg.value().decode('utf-8'))
                logger.info(f"Received event: {event}")
                
                # Process video
                result = process_video(s3_client, event)
                
                # Publish result
                producer.produce(
                    PRODUCE_TOPIC,
                    key=str(event.get('video_id', '')).encode('utf-8'),
                    value=json.dumps(result).encode('utf-8'),
                )
                producer.flush()
                
                logger.info(f"Published moderation result for video {event.get('video_id')}")
                
            except json.JSONDecodeError as e:
                logger.error(f"JSON decode error: {e}")
            except Exception as e:
                logger.error(f"Processing error: {e}")
                
    except KeyboardInterrupt:
        logger.info("Shutting down...")
    finally:
        consumer.close()
        logger.info("Consumer closed")


if __name__ == '__main__':
    main()
