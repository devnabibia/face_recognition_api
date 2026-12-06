import ipaddress
import socket
import urllib.error
import urllib.parse
import urllib.request
import cv2
import numpy as np
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, HttpUrl

app=FastAPI(title="SmartBrain OpenCV Face Detector")
detector=cv2.CascadeClassifier(cv2.data.haarcascades+"haarcascade_frontalface_default.xml")
class DetectRequest(BaseModel):
 image_url: HttpUrl

class NoRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,req,fp,code,msg,headers,newurl): return None

def get_image(raw):
 u=urllib.parse.urlparse(raw)
 if u.scheme!="https" or not u.hostname or u.username or u.password:
  raise HTTPException(400,"A public HTTPS image URL is required")
 try:
  addresses=socket.getaddrinfo(u.hostname,443,type=socket.SOCK_STREAM)
  if not addresses: raise HTTPException(400,"Image host could not be resolved")
  for item in addresses:
   if not ipaddress.ip_address(item[4][0]).is_global:
    raise HTTPException(400,"Private image hosts are not allowed")
 except socket.gaierror:
  raise HTTPException(400,"Image host could not be resolved")
 req=urllib.request.Request(raw,headers={"User-Agent":"SmartBrain-OpenCV/1.0"})
 try:
  with urllib.request.build_opener(NoRedirect).open(req,timeout=12) as res:
   if not res.headers.get("Content-Type","").lower().startswith("image/"):
    raise HTTPException(415,"URL must return an image")
   data=res.read(10*1024*1024+1)
   if len(data)>10*1024*1024: raise HTTPException(413,"Image exceeds 10 MB")
   return data
 except HTTPException: raise
 except (urllib.error.URLError,TimeoutError,OSError):
  raise HTTPException(400,"Could not download image")

@app.get("/health")
def health():
 if detector.empty(): raise HTTPException(503,"OpenCV model unavailable")
 return {"status":"ok","provider":"opencv-haar"}

@app.post("/detect")
def detect(payload:DetectRequest):
 if detector.empty(): raise HTTPException(503,"OpenCV model unavailable")
 raw=get_image(str(payload.image_url))
 image=cv2.imdecode(np.frombuffer(raw,dtype=np.uint8),cv2.IMREAD_COLOR)
 if image is None: raise HTTPException(415,"Unsupported image")
 h,w=image.shape[:2]
 if w<32 or h<32 or w*h>25000000: raise HTTPException(413,"Image dimensions outside supported limits")
 gray=cv2.cvtColor(image,cv2.COLOR_BGR2GRAY)
 boxes=detector.detectMultiScale(gray,scaleFactor=1.1,minNeighbors=5,minSize=(24,24))
 faces=[{"top_row":round(float(y)/h,6),"left_col":round(float(x)/w,6),"bottom_row":round(float(y+bh)/h,6),"right_col":round(float(x+bw)/w,6)} for x,y,bw,bh in boxes]
 return {"faces":faces}
