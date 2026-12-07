import { FormEvent, useEffect, useMemo, useState } from "react";

type Profile = { id:number; name:string; email:string; entries:number; joined:string; role?:string; status?:string };
type AdminUser = { id:number; name:string; email:string; entries:number; joined:string; role:string; status:string };
type AdminMetrics = { users:number; suspended_users:number; recognitions:number; recognitions_last_24h:number; security_events_last_24h:number; object_analyses:number; ocr_analyses:number; objects_detected:number; words_extracted:number; vision_analyses_last_24h:number };
type AdminEvent = { id:number; user_id:number; event_type:string; created_at:string };
type UserSession = {id:number;user_agent:string;ip_address:string;created_at:string;last_seen_at:string;expires_at:string;current:boolean};
type Face = { top_row:number; left_col:number; bottom_row:number; right_col:number };
type Detection = { provider:string; faces_detected:number; faces:Face[]; image_width:number; image_height:number; model:string; quality:{brightness:number;contrast:number;sharpness:number;assessment:string;notes:string[];method:string} };
type ObjectResult = { objects:Array<{label:string;confidence:number;box:Face}>; object_count:number; image_width:number; image_height:number; model:string };
type OCRResult = { text:string; word_count:number; words:Array<{text:string;confidence:number;box:{left:number;top:number;width:number;height:number}}> ; engine:string; truncated:boolean; image_width:number; image_height:number };
type VisionAnalytics = {total_analyses:number;face_analyses:number;object_analyses:number;ocr_analyses:number;objects_detected:number;words_extracted:number;average_processing_ms:number;daily_activity:Array<{day:string;count:number}>};
const configuredAPI = (import.meta.env.VITE_API_URL || "").trim();
const API = (configuredAPI || (import.meta.env.DEV ? "http://localhost:8080" : "")).replace(/\/$/, "");
async function apiFetch(path:string, init:RequestInit={}, authToken?:string) {
  if (!API) throw new Error("SmartBrain API is not configured. Set VITE_API_URL in the frontend deployment and rebuild.");
  const method=(init.method||"GET").toUpperCase();
  const retryable=method==="GET";
  const maxAttempts=retryable?2:1;
  for(let attempt=0;attempt<maxAttempts;attempt++) {
    const controller=new AbortController();
    const timeout=window.setTimeout(()=>controller.abort(),60000);
    const headers=new Headers(init.headers);
    if(init.body&&!(init.body instanceof FormData)&&!headers.has("Content-Type")) headers.set("Content-Type","application/json");
    if(authToken) headers.set("Authorization",`Bearer ${authToken}`);
    try {
      const response=await fetch(`${API}${path}`,{...init,headers,signal:controller.signal});
      const raw=await response.text();
      let body:any={};
      if(raw) {
        try { body=JSON.parse(raw); }
        catch { body={error:raw.slice(0,180)}; }
      }
      if(!response.ok) {
        if(retryable&&attempt+1<maxAttempts&&[429,502,503,504].includes(response.status)) {
          await new Promise(resolve=>window.setTimeout(resolve,700));
          continue;
        }
        throw new Error(body.error||`Request failed (${response.status})`);
      }
      return body;
    } catch(error) {
      if(error instanceof Error&&error.name==="AbortError") {
        throw new Error("The SmartBrain API took too long to respond. It may be waking up; please try again.");
      }
      if(error instanceof TypeError) {
        if(retryable&&attempt+1<maxAttempts) {
          await new Promise(resolve=>window.setTimeout(resolve,700));
          continue;
        }
        throw new Error("Cannot reach the SmartBrain API. Check your connection, API availability and CORS configuration, then try again.");
      }
      throw error;
    } finally {
      window.clearTimeout(timeout);
    }
  }
  throw new Error("The SmartBrain API is temporarily unavailable. Please try again.");
}
const dateLabel = (value:string) => new Date(value).toLocaleDateString(undefined,{month:"short",day:"numeric",year:"numeric"});
function App() {
  const [token,setToken] = useState(() => localStorage.getItem("smartbrain_token") || "");
  const [profile,setProfile] = useState<Profile|null>(null);
  const [authMode,setAuthMode] = useState<"login"|"register">("login");
  const [page,setPage] = useState("Overview");
  const [busy,setBusy] = useState(false);
  const [sessionRetryBusy,setSessionRetryBusy] = useState(false);
  const [error,setError] = useState("");
  const [notice,setNotice] = useState("");
  const [name,setName] = useState("");
  const [email,setEmail] = useState("");
  const [password,setPassword] = useState("");
  const [imageFile,setImageFile] = useState<File|null>(null);
  const [imagePreview,setImagePreview] = useState("");
  const [imageDimensions,setImageDimensions] = useState<{width:number;height:number}|null>(null);
  const [imageConfirmed,setImageConfirmed] = useState(false);
  const [onboardingVisible,setOnboardingVisible] = useState(()=>localStorage.getItem("smartbrain_onboarding_done")!=="1");
  const [result,setResult] = useState<Detection|null>(null);
  const [analysisMode,setAnalysisMode] = useState<"faces"|"objects"|"ocr">("faces");
  const [objectResult,setObjectResult] = useState<ObjectResult|null>(null);
  const [ocrResult,setOCRResult] = useState<OCRResult|null>(null);
  const [analytics,setAnalytics] = useState<VisionAnalytics>({total_analyses:0,face_analyses:0,object_analyses:0,ocr_analyses:0,objects_detected:0,words_extracted:0,average_processing_ms:0,daily_activity:[]});
  const [recent,setRecent] = useState<Array<{label:string;detail:string;time:string}>>([]);
  const [biometricConsent,setBiometricConsent] = useState(false);
  const [consentBusy,setConsentBusy] = useState(false);
  const [consentMessage,setConsentMessage] = useState("");
  const [adminUsers,setAdminUsers] = useState<AdminUser[]>([]);
  const [adminEvents,setAdminEvents] = useState<AdminEvent[]>([]);
  const [adminMetrics,setAdminMetrics] = useState<AdminMetrics>({users:0,suspended_users:0,recognitions:0,recognitions_last_24h:0,security_events_last_24h:0,object_analyses:0,ocr_analyses:0,objects_detected:0,words_extracted:0,vision_analyses_last_24h:0});
  const [activityQuery,setActivityQuery] = useState("");
  const [activityFilter,setActivityFilter] = useState("all");
  const [notificationsOpen,setNotificationsOpen] = useState(false);
  const [theme,setTheme] = useState<"dark"|"light">(()=>localStorage.getItem("smartbrain_theme")==="light"?"light":"dark");
  const [apiStatus,setApiStatus] = useState<"checking"|"online"|"offline">("checking");
  const [detectorStatus,setDetectorStatus] = useState<"checking"|"online"|"offline">("checking");
  const [databaseStatus,setDatabaseStatus] = useState<"checking"|"online"|"offline">("checking");
  const [deletePassword,setDeletePassword] = useState("");
  const [deleteConfirm,setDeleteConfirm] = useState("");
  const [deleteBusy,setDeleteBusy] = useState(false);
  const [privacyMessage,setPrivacyMessage] = useState("");
  const [sessions,setSessions] = useState<UserSession[]>([]);
  const [sessionsBusy,setSessionsBusy] = useState(false);
  const [profileName,setProfileName] = useState("");
  const [profileBusy,setProfileBusy] = useState(false);
  const [profileMessage,setProfileMessage] = useState("");
  const [helpOpen,setHelpOpen] = useState(false);
  const firstName = useMemo(()=>profile?.name?.split(" ")[0] || "there",[profile]);
  const filteredActivity = useMemo(()=>recent.filter(item=>{
    const matchesQuery=(item.label+" "+item.detail).toLowerCase().includes(activityQuery.toLowerCase());
    const matchesFilter=activityFilter==="all" || (activityFilter==="today" && new Date(item.time).toDateString()===new Date().toDateString()) || (activityFilter==="completed" && item.detail.toLowerCase().includes("completed")) || (activityFilter==="week" && Date.now()-new Date(item.time).getTime()<=7*24*60*60*1000);
    return matchesQuery && matchesFilter;
  }),[recent,activityQuery,activityFilter]);
  const todayCount = useMemo(()=>recent.filter(item=>new Date(item.time).toDateString()===new Date().toDateString()).length,[recent]);
  const weeklyActivity = useMemo(()=>Array.from({length:7},(_,index)=>{const day=new Date();day.setHours(0,0,0,0);day.setDate(day.getDate()-(6-index));const key=`${day.getFullYear()}-${String(day.getMonth()+1).padStart(2,"0")}-${String(day.getDate()).padStart(2,"0")}`;return {label:day.toLocaleDateString(undefined,{weekday:"short"}),count:analytics.daily_activity.find(item=>item.day===key)?.count||0};}),[analytics.daily_activity]);
  const weeklyTotal = useMemo(()=>weeklyActivity.reduce((sum,day)=>sum+day.count,0),[weeklyActivity]);
  const averageFaces = useMemo(()=>{const counts=recent.map(item=>item.detail.match(/· (\d+) face\(s\)/)?.[1]).filter((value):value is string=>value!==undefined).map(Number);return counts.length?(counts.reduce((sum,value)=>sum+value,0)/counts.length).toFixed(1):"—";},[recent]);
  async function request<T>(path:string,init:RequestInit={}) {
    return await apiFetch(path, init, token) as T;
  }
  async function loadAdminData(){ const [users,events,metrics]=await Promise.all([request<{users:AdminUser[]}>("/api/v1/admin/users"),request<{events:AdminEvent[]}>("/api/v1/admin/security-events"),request<AdminMetrics>("/api/v1/admin/metrics")]); setAdminUsers(users.users); setAdminEvents(events.events); setAdminMetrics(metrics); }
  async function changeAccountStatus(userId:number,status:"active"|"suspended"){ await request<{id:number;status:string}>(`/api/v1/admin/users/${userId}/status`,{method:"PATCH",body:JSON.stringify({status})}); await loadAdminData(); setNotice(`Account ${userId} is now ${status}.`); }
  async function exportAccounts(){ const headers=new Headers({Authorization:`Bearer ${token}`}); const response=await fetch(`${API}/api/v1/admin/export/users.csv`,{headers}); if(!response.ok) throw new Error("Could not export accounts."); const blob=await response.blob(); const url=URL.createObjectURL(blob); const link=document.createElement("a"); link.href=url; link.download="smartbrain-users.csv"; link.click(); URL.revokeObjectURL(url); }
  async function saveProfile(e:FormEvent){ e.preventDefault(); setProfileBusy(true); setProfileMessage(""); try { const data=await request<Profile>("/api/v1/profile",{method:"PATCH",body:JSON.stringify({name:profileName})}); setProfile(data); setProfileMessage("Profile updated."); setNotice("Your profile was updated."); } catch(err){setProfileMessage(err instanceof Error?err.message:"Could not update profile.");} finally{setProfileBusy(false);} }
  async function loadSessions(){setSessionsBusy(true);try{const data=await request<{sessions:UserSession[]}>("/api/v1/sessions");setSessions(data.sessions);}finally{setSessionsBusy(false);}}
  async function revokeSession(sessionId:number){const isCurrent=sessions.find(item=>item.id===sessionId)?.current===true;await request<{revoked:boolean}>(`/api/v1/sessions/${sessionId}`,{method:"DELETE"});setNotice("The selected session has been revoked.");if(isCurrent){await logout(false);return;}await loadSessions();}
  async function exportPersonalData(){ const response=await fetch(`${API}/api/v1/account/export`,{headers:{Authorization:`Bearer ${token}`}}); if(!response.ok) throw new Error("Could not export account data."); const blob=await response.blob(); const url=URL.createObjectURL(blob); const link=document.createElement("a"); link.href=url; link.download="smartbrain-account-export.json"; link.click(); URL.revokeObjectURL(url); }
  async function deletePersonalAccount(){ if(deleteConfirm!=="DELETE MY ACCOUNT"||!deletePassword) {setPrivacyMessage("Enter your password and exact confirmation phrase.");return;} setDeleteBusy(true);setPrivacyMessage("");try{const response=await fetch(`${API}/api/v1/account`,{method:"DELETE",headers:{"Content-Type":"application/json",Authorization:`Bearer ${token}`},body:JSON.stringify({password:deletePassword,confirmation:deleteConfirm})});if(!response.ok){let body:any={};try{body=await response.json();}catch{}throw new Error(body.error||"Account deletion failed.");}logout();}catch(err){setPrivacyMessage(err instanceof Error?err.message:"Account deletion failed.");}finally{setDeleteBusy(false);}}
  function exportHistory(){ const rows=[["Activity","Details","Time"],...recent.map(item=>[item.label,item.detail,item.time])]; const csv=rows.map(row=>row.map(value=>`"${String(value).replaceAll('"','""')}"`).join(",")).join("\r\n"); const blob=new Blob([csv],{type:"text/csv;charset=utf-8"}); const url=URL.createObjectURL(blob); const link=document.createElement("a"); link.href=url; link.download="smartbrain-activity.csv"; link.click(); URL.revokeObjectURL(url); }
  async function loadHistory() {
    const [data,vision,summary]=await Promise.all([
      request<{events:Array<{id:number;provider:string;status:string;face_count:number;image_width:number;image_height:number;created_at:string}>}>("/api/v1/recognitions"),
      request<{events:Array<{id:number;capability:string;result_count:number;image_width:number;image_height:number;processing_ms:number;created_at:string}>}>("/api/v1/vision/events"),
      request<VisionAnalytics>("/api/v1/vision/analytics")
    ]);
    setAnalytics(summary);
    const faceItems=data.events.map(event=>({label:"Face detection",detail:event.status==="completed"?`Completed · ${event.face_count} face(s) · ${event.image_width}×${event.image_height}px`:"Analysis status: "+event.status,time:event.created_at}));
    const visionItems=vision.events.map(event=>({label:event.capability==="ocr"?"Document OCR":"Object detection",detail:`Completed · ${event.result_count} results · ${event.image_width}×${event.image_height}px · ${event.processing_ms}ms`,time:event.created_at}));
    setRecent([...faceItems,...visionItems].sort((a,b)=>new Date(b.time).getTime()-new Date(a.time).getTime()).slice(0,100));
  }
  async function loadProfile(currentToken=token) {
    try {
      const data = await apiFetch("/api/v1/profile", {}, currentToken) as Profile;
      setProfile(data);
    } catch (error) {
      if (error instanceof Error && /401|invalid or expired|session/i.test(error.message)) {
        throw new Error("Your session expired. Please sign in again.");
      }
      throw error;
    }
  }
  useEffect(()=>{ document.documentElement.dataset.theme=theme; localStorage.setItem("smartbrain_theme",theme); },[theme]);
  useEffect(()=>{ if(!imageFile){setImagePreview("");return;} const url=URL.createObjectURL(imageFile); setImagePreview(url); return ()=>URL.revokeObjectURL(url); },[imageFile]);
  useEffect(()=>{ let active=true; const check=()=>apiFetch("/health/details",{},undefined).then((data:{api?:string;detector?:string;database?:string})=>{if(active){setApiStatus(data.api==="online"?"online":"offline");setDatabaseStatus(data.database==="online"?"online":"offline");setDetectorStatus(data.detector==="online"?"online":"offline");}}).catch(()=>{if(active){setApiStatus("offline");setDatabaseStatus("offline");setDetectorStatus("offline");}}); check(); const timer=window.setInterval(check,60000); return ()=>{active=false;window.clearInterval(timer);}; },[]);
  useEffect(()=>{ if(profile) setProfileName(profile.name); },[profile]);
  useEffect(()=>{if(token&&profile&&page==="Settings"){loadSessions().catch(err=>setPrivacyMessage(err instanceof Error?err.message:"Could not load sessions."));}},[token,profile,page]);
  useEffect(()=>{
    if(!token) return;
    let active=true;
    (async()=>{
      try {
        await loadProfile(token);
      } catch(err) {
        if(!active) return;
        const message=err instanceof Error?err.message:"Could not restore your session.";
        const invalidSession=/401|invalid or expired|session expired|account is unavailable|account is suspended/i.test(message);
        if(invalidSession) {
          localStorage.removeItem("smartbrain_token");
          setToken("");
          setProfile(null);
        } else {
          setError("SmartBrain could not reconnect. Your saved session has been kept; check your connection and retry.");
        }
        return;
      }
      try {
        await loadHistory();
      } catch(err) {
        if(active) setError(err instanceof Error?"Your session is active, but activity history could not be loaded.":"Your session is active, but activity history is temporarily unavailable.");
      }
    })();
    return ()=>{active=false;};
  },[]);
  useEffect(()=>{ if(!token) return; apiFetch("/api/v1/biometric-consent",{},token).then((data:{granted:boolean})=>setBiometricConsent(data.granted)).catch(()=>setConsentMessage("Consent status could not be loaded. Check your API connection.")); },[token]);
  async function retrySession() {
    if(!token||sessionRetryBusy) return;
    setSessionRetryBusy(true);
    setError("");
    try {
      await loadProfile(token);
      try {
        await loadHistory();
      } catch {
        setError("Your session is active, but activity history is temporarily unavailable.");
      }
    } catch(err) {
      setError(err instanceof Error?err.message:"SmartBrain could not restore your saved session. Please try again.");
    } finally {
      setSessionRetryBusy(false);
    }
  }
  async function authenticate(e:FormEvent) {
    e.preventDefault(); setBusy(true); setError("");
    try {
      const payload = authMode==="register" ? {name,email,password} : {email,password};
      const data=await request<{token:string}>(`/api/v1/auth/${authMode==="register"?"register":"login"}`,{method:"POST",body:JSON.stringify(payload)});
      localStorage.setItem("smartbrain_token",data.token); setToken(data.token); await loadProfile(data.token); setNotice(authMode==="register"?"Your workspace is ready.":"Welcome back."); setPage("Overview");
    } catch(err){setError(err instanceof Error?err.message:"Something went wrong.");}
    finally{setBusy(false);}
  }
  async function detect(e:FormEvent) {
    e.preventDefault();
    if(!imageFile){setError("Choose an image file first.");return;}
    if(!imageConfirmed){setError("Please confirm you have permission to analyze this image.");return;}
    setBusy(true); setError(""); setNotice(""); setResult(null); setObjectResult(null); setOCRResult(null);
    try {
      const form=new FormData(); form.append("file",imageFile);
      if(analysisMode==="faces") {
        const data=await request<Detection>("/api/v1/recognitions",{method:"POST",body:form});
        setResult(data);
      } else if(analysisMode==="objects") {
        const data=await request<ObjectResult>("/api/v1/vision/objects",{method:"POST",body:form});
        setObjectResult(data);
      } else {
        const data=await request<OCRResult>("/api/v1/vision/ocr",{method:"POST",body:form});
        setOCRResult(data);
      }
      setNotice("Analysis completed. The uploaded image was processed for this request and is not retained.");
      await Promise.all([loadProfile(),loadHistory()]);
    } catch(err){setError(err instanceof Error?err.message:"Could not analyze this image.");}
    finally{setBusy(false);}
  }
  async function copyOCRText(){if(!ocrResult?.text)return;try{await navigator.clipboard.writeText(ocrResult.text);setNotice("Extracted text copied to clipboard.");}catch{setError("Clipboard access is unavailable in this browser.");}}
  function downloadOCRText(){if(!ocrResult?.text)return;const blob=new Blob([ocrResult.text],{type:"text/plain;charset=utf-8"});const url=URL.createObjectURL(blob);const link=document.createElement("a");link.href=url;link.download="smartbrain-extracted-text.txt";link.click();URL.revokeObjectURL(url);}
  async function downloadAnnotatedImage(){
    if(!imageFile||!result) return;
    const image=new Image();
    const source=URL.createObjectURL(imageFile);
    try {
      await new Promise<void>((resolve,reject)=>{image.onload=()=>resolve();image.onerror=()=>reject(new Error("Could not load the selected image."));image.src=source;});
      const canvas=document.createElement("canvas");canvas.width=image.naturalWidth;canvas.height=image.naturalHeight;
      const context=canvas.getContext("2d");if(!context) throw new Error("Image annotation is not supported in this browser.");
      context.drawImage(image,0,0);
      context.lineWidth=Math.max(2,Math.round(canvas.width/350));context.strokeStyle="#27e0c2";context.fillStyle="#27e0c2";
      context.font=`bold ${Math.max(13,Math.round(canvas.width/55))}px sans-serif`;
      result.faces.forEach((face,index)=>{const x=face.left_col*canvas.width,y=face.top_row*canvas.height,w=(face.right_col-face.left_col)*canvas.width,h=(face.bottom_row-face.top_row)*canvas.height;context.strokeRect(x,y,w,h);context.fillText(`Face ${index+1}`,x,Math.max(18,y-6));});
      const blob=await new Promise<Blob>((resolve,reject)=>canvas.toBlob(value=>value?resolve(value):reject(new Error("Could not create annotated image.")),"image/png"));
      const url=URL.createObjectURL(blob);const link=document.createElement("a");link.href=url;link.download="smartbrain-detection-result.png";link.click();URL.revokeObjectURL(url);
    } catch(err){setError(err instanceof Error?err.message:"Could not export annotated image.");}
    finally{URL.revokeObjectURL(source);}
  }
  async function toggleBiometricConsent(){ setConsentBusy(true); setConsentMessage(""); try { const data=await request<{granted:boolean}>("/api/v1/biometric-consent",{method:biometricConsent?"DELETE":"PUT",...(biometricConsent?{}:{body:JSON.stringify({consent:true,consent_version:"2026-12-06-v1"})})}); setBiometricConsent(data.granted); setConsentMessage(data.granted?"Consent recorded. Face enrollment is still not available.":"Consent revoked."); } catch(err){setConsentMessage(err instanceof Error?err.message:"Could not update consent.");} finally{setConsentBusy(false);} }
  async function logout(revoke=true){if(revoke&&token){try{await apiFetch("/api/v1/auth/logout",{method:"POST"},token);}catch{/* Local sign-out still clears this browser token. */}}localStorage.removeItem("smartbrain_token");setToken("");setProfile(null);setResult(null);setObjectResult(null);setOCRResult(null);setImageFile(null);setImageDimensions(null);setImageConfirmed(false);setRecent([]);setAnalytics({total_analyses:0,face_analyses:0,object_analyses:0,ocr_analyses:0,objects_detected:0,words_extracted:0,average_processing_ms:0,daily_activity:[]});setSessions([]);setPage("Overview");}
  if(!token || !profile) return <main className="auth-shell"><div className="auth-art"><div className="brand"><span className="brand-mark">S</span> smartbrain</div><div className="art-copy"><span className="eyebrow">FACE INTELLIGENCE WORKSPACE</span><h1>See clearly.<br/><em>Understand responsibly.</em></h1><p>A focused workspace for consent-first face analysis, built with open tools and transparent controls.</p><div className="art-orbit"><div className="orbit-ring ring-one"/><div className="orbit-ring ring-two"/><div className="orbit-core"><span>SB</span></div><i className="orbit-dot dot-one"/><i className="orbit-dot dot-two"/></div></div><span className="art-foot">PRIVATE BY DESIGN · BUILT FOR CONTROL</span></div><section className="auth-panel"><div className="auth-card"><span className="eyebrow">YOUR WORKSPACE</span><h2>{authMode==="login"?"Welcome back":"Create your account"}</h2><p className="muted">{authMode==="login"?"Sign in to continue to SmartBrain.":"Start with a secure personal workspace."}</p>{token&&!profile&&<div className="session-recovery"><p className="muted">A saved session was found on this device.</p><button type="button" className="secondary full" onClick={retrySession} disabled={sessionRetryBusy}>{sessionRetryBusy?"Reconnecting…":"Retry saved session"}</button></div>}<form onSubmit={authenticate} className="stack">{authMode==="register"&&<label>Full name<input value={name} onChange={e=>setName(e.target.value)} placeholder="Your name" required minLength={2}/></label>}<label>Email address<input type="email" value={email} onChange={e=>setEmail(e.target.value)} placeholder="you@example.com" required/></label><label>Password<input type="password" value={password} onChange={e=>setPassword(e.target.value)} placeholder="At least 8 characters" minLength={8} required/></label>{error&&<div className="alert error">{error}</div>}<button className="primary full" disabled={busy}>{busy?"Please wait…":authMode==="login"?"Sign in":"Create workspace"} <span>↗</span></button></form><p className="switch-auth">{authMode==="login"?"New to SmartBrain?":"Already have an account?"} <button onClick={()=>{setAuthMode(authMode==="login"?"register":"login");setError("");}}>{authMode==="login"?"Create an account":"Sign in"}</button></p><div className="privacy-note"><span>◇</span> Use only images you have permission to process. Face data is sensitive.</div></div></section></main>;
  const nav=[["Overview","⌂"],["Vision studio","◎"],["Activity","↗"],["Settings","⚙"]]; if(profile.role==="admin") nav.push(["Admin","⚑"]);
  return <div className="app-shell"><aside className="sidebar"><div className="brand"><span className="brand-mark">S</span> smartbrain</div><div className="workspace-label">WORKSPACE</div><nav>{nav.map(([label,icon])=><button key={label} className={page===label?"nav-item active":"nav-item"} onClick={()=>{setPage(label);if(label==="Admin")loadAdminData().catch(err=>setError(err instanceof Error?err.message:"Could not load admin data."));}}><span>{icon}</span>{label}{label==="Vision studio"&&<b className="nav-live"/>}</button>)}</nav><div className="side-bottom"><div className="side-tip"><span className="tip-icon">✳</span><strong>Privacy first</strong><p>Process only images with appropriate consent and a lawful basis.</p></div><button className="user-chip" onClick={()=>logout()}><span className="avatar">{profile.name.slice(0,1).toUpperCase()}</span><span className="user-meta"><b>{profile.name}</b><small>{profile.email}</small></span><span className="logout">↗</span></button></div></aside><main className="main-area"><header className="topbar"><div><span className="crumb">Workspace /</span> <b>{page}</b></div><div className="top-right"><span className={`status ${apiStatus}`}><i/> API {apiStatus==="checking"?"checking":apiStatus}</span><div className="notification-wrap"><button className="notification-button" aria-label="Notifications" onClick={()=>setNotificationsOpen(v=>!v)}>♢{recent.length>0&&<b>{recent.length>9?"9+":recent.length}</b>}</button>{notificationsOpen&&<div className="notification-popover"><strong>Recent notifications</strong>{recent.length?recent.slice(0,5).map((item,i)=><div className="notification-item" key={i}><b>{item.label}</b><small>{item.detail} · {new Date(item.time).toLocaleString()}</small></div>):<p className="muted">No notifications yet.</p>}<button className="text-button" onClick={()=>{setPage("Activity");setNotificationsOpen(false);}}>View activity ↗</button></div>}</div><span className="avatar small">{profile.name.slice(0,1).toUpperCase()}</span></div></header><div className="content">{onboardingVisible&&<div className="onboarding-banner"><div><b>Welcome to SmartBrain</b><p>Choose a tool, upload an image from your device, and review results. Face detection locates face regions but does not identify people.</p></div><button className="secondary compact" onClick={()=>{localStorage.setItem("smartbrain_onboarding_done","1");setOnboardingVisible(false);}}>Got it</button></div>}{error&&<div className="alert error">{error}</div>}{notice&&<div className="alert success">{notice}</div>}{page==="Overview"&&<><div className="page-heading"><div><span className="eyebrow">YOUR OVERVIEW</span><h1>Good day, {firstName}<span className="wave">✳</span></h1><p className="muted">A clear view of your computer-vision workspace.</p></div><button className="primary" onClick={()=>setPage("Vision studio")}>New analysis <span>↗</span></button></div><div className="metric-grid"><article className="metric-card"><div className="metric-top"><span>Total analyses</span><span className="metric-icon">◎</span></div><strong>{analytics.total_analyses}</strong><small>All-time completed requests · {todayCount} recent today</small></article><article className="metric-card"><div className="metric-top"><span>Workspace status</span><span className="metric-icon green">✓</span></div><strong className="metric-word">Active</strong><small>Your account is ready to use</small></article><article className="metric-card"><div className="metric-top"><span>Member since</span><span className="metric-icon">◷</span></div><strong className="metric-date">{dateLabel(profile.joined)}</strong><small>Personal workspace</small></article></div><div className="section-heading"><div><h2>Weekly activity</h2><p className="muted">All completed analysis events across your enabled tools.</p></div><span className="section-count">LAST 7 DAYS</span></div><div className="weekly-summary"><span><b>{weeklyTotal}</b><small>analyses this week</small></span><span><b>{averageFaces}</b><small>average faces per recent image</small></span><span><b>{analytics.objects_detected}</b><small>objects detected</small></span><span><b>{analytics.words_extracted}</b><small>words extracted</small></span><span><b>{analytics.average_processing_ms?`${(analytics.average_processing_ms/1000).toFixed(1)}s`:"—"}</b><small>average object/OCR time</small></span></div><div className="weekly-chart" aria-label="Weekly analysis activity">{weeklyActivity.map(day=><div className="weekly-day" key={day.label}><div className="weekly-bar-track"><span style={{height:`${Math.max(5,day.count/Math.max(1,...weeklyActivity.map(item=>item.count))*100)}%`}}/></div><b>{day.count}</b><small>{day.label}</small></div>)}</div><div className="section-heading"><div><h2>Get started</h2><p className="muted">Choose what you want to do next.</p></div><span className="section-count">01 — 02</span></div><div className="action-grid"><button className="action-card" onClick={()=>setPage("Face analysis")}><span className="action-icon">◎</span><span className="action-kicker">ANALYSIS</span><strong>Detect faces in an image</strong><p>Upload an image from your device and inspect face regions detected by OpenCV.</p><span className="action-link">Open face analysis ↗</span></button><button className="action-card" onClick={()=>{setAnalysisMode("objects");setPage("Vision studio");}}><span className="action-icon">⌁</span><span className="action-kicker">VISION TOOLS</span><strong>Find objects and extract text</strong><p>Detect common objects or use OCR to read receipts, forms and documents.</p><span className="action-link">Open vision tools ↗</span></button></div><div className="section-heading"><div><h2>Recent activity</h2><p className="muted">Activity in this browser session.</p></div><button className="text-button" onClick={()=>setPage("Activity")}>View activity ↗</button></div><ActivityList items={recent}/></>}{page==="Vision studio"&&<><div className="page-heading"><div><span className="eyebrow">OPEN-CV ENGINE</span><h1>{analysisMode==="faces"?"Face detection":analysisMode==="objects"?"Object detection":"Document OCR"}</h1><p className="muted">{analysisMode==="faces"?"Locate face regions without identifying people.":analysisMode==="objects"?"Find common objects in an image.":"Extract readable text from receipts, forms and documents."}</p></div><span className="engine-pill"><i/> {analysisMode==="faces"?"OPENCV FACE":analysisMode==="objects"?"MOBILENET SSD":"TESSERACT OCR"}</span></div><div className="analysis-layout"><section className="panel analysis-panel"><div className="panel-heading"><div><h2>Analyze an image</h2><p>Choose a photo from your device to begin.</p></div><span className="step-number">01</span></div><form onSubmit={detect} className="stack"><label>Analysis type<select value={analysisMode} onChange={e=>{setAnalysisMode(e.target.value as "faces"|"objects"|"ocr");setResult(null);setObjectResult(null);setOCRResult(null);}}><option value="faces">Face detection</option><option value="objects">Object detection</option><option value="ocr">Document OCR</option></select></label><label>Image file<input type="file" accept="image/jpeg,image/png,image/webp" onChange={e=>{const file=e.target.files?.[0]||null;setError("");setResult(null);setImageDimensions(null);setImageConfirmed(false);setObjectResult(null);setOCRResult(null);if(file&&file.size>10*1024*1024){setError("Image must be 10 MB or smaller.");e.target.value="";setImageFile(null);return;}if(file&&!["image/jpeg","image/png","image/webp"].includes(file.type)){setError("Choose a JPG, PNG or WebP image.");e.target.value="";setImageFile(null);return;}setImageFile(file);}}/></label>{imageFile&&<div className="selected-file"><span>▧</span><div><b>{imageFile.name}</b><small>{(imageFile.size/1024/1024).toFixed(2)} MB · {imageFile.type.replace("image/","").toUpperCase()}</small></div><button type="button" className="text-button" onClick={()=>{setImageFile(null);setImageDimensions(null);setImageConfirmed(false);setResult(null);setObjectResult(null);setOCRResult(null);}}>Remove</button></div>}{imagePreview&&<div className="image-preview-card"><b>Image preview</b><img src={imagePreview} alt="Preview of selected image" onLoad={e=>setImageDimensions({width:e.currentTarget.naturalWidth,height:e.currentTarget.naturalHeight})}/>{imageDimensions&&<small>{imageDimensions.width} × {imageDimensions.height} pixels {imageDimensions.width<240||imageDimensions.height<240?"· Low resolution may reduce detection quality.":"· Dimensions suitable for preview."}</small>}</div>}<label className="confirm-image"><input type="checkbox" checked={imageConfirmed} onChange={e=>setImageConfirmed(e.target.checked)}/> I have permission and a lawful basis to submit this image for analysis.</label><div className="helper-box"><span>ⓘ</span><p>JPG, PNG and WebP files up to 10 MB are supported. Images are processed in memory and are not saved by SmartBrain. Do not submit private, sensitive, or non-consensual images.</p></div><button className="primary" disabled={busy||!imageConfirmed||!imageFile}>{busy?"Analyzing image…":analysisMode==="faces"?"Run face detection":analysisMode==="objects"?"Detect objects":"Extract text"} <span>↗</span></button></form>{result&&<div className="result-box"><div className="result-head"><span className="result-check">✓</span><div><b>Analysis complete</b><small>{result.model||"OpenCV face detector"} · {result.image_width} × {result.image_height}px</small></div><strong>{result.faces_detected} found</strong></div><div className="quality-panel"><div className="quality-heading"><b>Image quality insights</b><span className={result.quality?.assessment==="looks_usable"?"quality-good":"quality-review"}>{result.quality?.assessment==="looks_usable"?"Looks usable":"Review image"}</span></div><div className="quality-metrics"><div><strong>{result.quality?.brightness??"—"}</strong><small>Brightness</small></div><div><strong>{result.quality?.contrast??"—"}</strong><small>Contrast</small></div><div><strong>{result.quality?.sharpness??"—"}</strong><small>Sharpness</small></div></div>{result.quality?.notes?.length?<ul>{result.quality.notes.map((note,i)=><li key={i}>{note}</li>)}</ul>:<small>No obvious brightness, contrast or sharpness issue was flagged.</small>}<small className="quality-disclaimer">Heuristic image measurements only; not a guarantee of image quality or face-detection accuracy.</small></div><div className="result-actions"><button type="button" className="secondary" onClick={downloadAnnotatedImage}>Download annotated image ↓</button><small>Created locally in your browser; not uploaded or stored.</small></div>{result.faces.length>0?<div className="face-list">{result.faces.map((face,i)=><div className="face-row" key={i}><span>Face region {i+1}</span><code>{Math.round(face.left_col*100)}%, {Math.round(face.top_row*100)}% · {Math.round((face.right_col-face.left_col)*100)}% × {Math.round((face.bottom_row-face.top_row)*100)}%</code></div>)}</div>:<p className="muted result-empty">No face regions were detected in this image.</p>}</div>}{objectResult&&<div className="result-box"><div className="result-head"><span className="result-check">✓</span><div><b>Object detection complete</b><small>{objectResult.model} · {objectResult.image_width} × {objectResult.image_height}px</small></div><strong>{objectResult.object_count} found</strong></div>{objectResult.objects.length?<div className="face-list">{objectResult.objects.map((item,i)=><div className="face-row" key={i}><span>{item.label}</span><code>{Math.round(item.confidence*100)}% · {Math.round(item.box.left_col*100)}%, {Math.round(item.box.top_row*100)}%</code></div>)}</div>:<p className="muted result-empty">No supported objects were detected.</p>}<small className="quality-disclaimer">Model scores are object-detector confidence values, not face identity or biometric confidence.</small></div>}{ocrResult&&<div className="result-box"><div className="result-head"><span className="result-check">✓</span><div><b>Text extraction complete</b><small>{ocrResult.engine} · {ocrResult.image_width} × {ocrResult.image_height}px</small></div><strong>{ocrResult.word_count} words</strong></div><textarea className="ocr-output" value={ocrResult.text} readOnly rows={8} aria-label="Extracted document text"/><div className="result-actions"><button type="button" className="secondary" onClick={copyOCRText}>Copy text</button><button type="button" className="secondary" onClick={downloadOCRText}>Download .txt</button><small>{ocrResult.truncated?"Output was shortened to fit the response.":"Extracted text is not saved in SmartBrain history."}</small></div>{ocrResult.words.length>0&&<small className="quality-disclaimer">Word boxes and OCR confidence are available in the response. Review extracted text before relying on it.</small>}</div>}</section><aside className="panel info-panel"><span className="info-symbol">✳</span><span className="eyebrow">WHAT THIS DOES</span><h3>{analysisMode==="faces"?"Detection, not identification.":analysisMode==="objects"?"Find common objects.":"Extract and review text."}</h3><p>{analysisMode==="faces"?"SmartBrain locates face-shaped regions using an OpenCV Haar-cascade model. It does not recognize names, verify identities, or compare people.":analysisMode==="objects"?"MobileNet-SSD detects a limited set of common object classes. Results may be missed or incorrectly labelled.":"Tesseract reads visible text from document images. OCR may misread characters, so verify names, amounts and reference numbers against the original."}</p><div className="info-divider"/><b>Before you submit</b><ul><li>Use only images you have permission and a lawful basis to process.</li><li>Upload a JPG, PNG or WebP image (up to 10 MB).</li><li>Review automated results before using them.</li></ul></aside></div></>}{page==="Activity"&&<><div className="page-heading"><div><span className="eyebrow">WORKSPACE LOG</span><h1>Activity</h1><p className="muted">Search and filter your recent analysis history.</p></div></div><div className="activity-tools"><button className="secondary" onClick={exportHistory}>Export activity CSV ↓</button><input aria-label="Search activity" value={activityQuery} onChange={e=>setActivityQuery(e.target.value)} placeholder="Search activity…"/><select aria-label="Filter activity" value={activityFilter} onChange={e=>setActivityFilter(e.target.value)}><option value="all">All activity</option><option value="today">Today</option><option value="week">Last 7 days</option><option value="completed">Completed</option></select></div><section className="panel"><ActivityList items={filteredActivity}/></section></>}{page==="Admin"&&profile.role==="admin"&&<><div className="page-heading"><div><span className="eyebrow">CONTROL ROOM</span><h1>Administration</h1><p className="muted">Account overview and security audit events.</p></div><button className="secondary" onClick={()=>loadAdminData().catch(err=>setError(err instanceof Error?err.message:"Could not refresh admin data."))}>Refresh</button></div><div className="metric-grid"><article className="metric-card"><div className="metric-top"><span>Registered accounts</span><span className="metric-icon">♙</span></div><strong>{adminMetrics.users}</strong><small>{adminMetrics.suspended_users} suspended</small></article><article className="metric-card"><div className="metric-top"><span>Face analyses</span><span className="metric-icon">◎</span></div><strong>{adminMetrics.recognitions}</strong><small>{adminMetrics.recognitions_last_24h} in the last 24 hours</small></article><article className="metric-card"><div className="metric-top"><span>Security events</span><span className="metric-icon green">✓</span></div><strong>{adminEvents.length}</strong><small>{adminMetrics.security_events_last_24h} in the last 24 hours</small></article><article className="metric-card"><div className="metric-top"><span>Vision tools</span><span className="metric-icon">⌁</span></div><strong>{adminMetrics.object_analyses+adminMetrics.ocr_analyses}</strong><small>{adminMetrics.vision_analyses_last_24h} in 24 hours · {adminMetrics.objects_detected} objects · {adminMetrics.words_extracted} words</small></article></div><div className="section-heading"><div><h2>Accounts</h2><p className="muted">Suspend or reactivate standard user accounts. Administrator accounts are protected.</p></div><button className="secondary" onClick={()=>exportAccounts().catch(err=>setError(err instanceof Error?err.message:"Export failed."))}>Export CSV ↓</button></div><section className="panel"><div className="activity-list">{adminUsers.map(user=><div className="activity-row admin-account" key={user.id}><span className="activity-icon">{user.role==="admin"?"⚑":"♙"}</span><div className="account-details"><b>{user.name} · {user.role}</b><small>{user.email} · {user.entries} face analyses · {dateLabel(user.joined)}</small></div><span className={user.status==="suspended"?"account-state suspended":"account-state"}>{user.status}</span>{user.role!=="admin"&&<button className="secondary compact" onClick={()=>changeAccountStatus(user.id,user.status==="suspended"?"active":"suspended").catch(err=>setError(err instanceof Error?err.message:"Could not update account."))}>{user.status==="suspended"?"Reactivate":"Suspend"}</button>}</div>)}</div></section><div className="section-heading"><div><h2>Security events</h2><p className="muted">Account access, failed sign-ins, administrative actions and security alerts.</p></div></div><section className="panel"><div className="activity-list">{adminEvents.map(event=><div className="activity-row" key={event.id}><span className="activity-icon">◇</span><div><b>{event.event_type}</b><small>Account ID {event.user_id}</small></div><time>{new Date(event.created_at).toLocaleString()}</time></div>)}</div></section></>}{page==="Settings"&&<><div className="page-heading"><div><span className="eyebrow">ACCOUNT</span><h1>Settings</h1><p className="muted">Your SmartBrain workspace details.</p></div></div><section className="panel settings-panel"><div className="settings-row"><div><b>Profile settings</b><p className="muted">Update the name displayed in your workspace.</p></div><form className="profile-edit" onSubmit={saveProfile}><input value={profileName} onChange={e=>setProfileName(e.target.value)} minLength={2} maxLength={80} required aria-label="Display name"/><button className="secondary" disabled={profileBusy}>{profileBusy?"Saving…":"Save profile"}</button>{profileMessage&&<small>{profileMessage}</small>}<small>{profile.email}</small></form></div><div className="settings-row"><div><b>Biometric consent</b><p className="muted">Optional consent for a future identity-verification feature. This does not enroll a face or enable matching.</p></div><div className="consent-control"><strong>{biometricConsent?"Granted":"Not granted"}</strong><button className="secondary" disabled={consentBusy} onClick={toggleBiometricConsent}>{consentBusy?"Saving…":biometricConsent?"Revoke consent":"Grant consent"}</button>{consentMessage&&<small>{consentMessage}</small>}</div></div><div className="settings-row"><div><b>Appearance</b><p className="muted">Choose a comfortable display theme.</p></div><button className="secondary" onClick={()=>setTheme(theme==="dark"?"light":"dark")}>{theme==="dark"?"Switch to light":"Switch to dark"} mode</button></div><div className="settings-row"><div><b>Help and guidance</b><p className="muted">Quick answers about using SmartBrain responsibly.</p></div><button className="secondary" onClick={()=>setHelpOpen(v=>!v)}>{helpOpen?"Hide help":"Open help"}</button></div>{helpOpen&&<div className="help-panel"><b>Using SmartBrain</b><p>Face analysis detects face-shaped regions; it does not identify people or verify identity.</p><p>Only submit images you have permission and a lawful basis to process. Your recent analyses are available under Activity.</p><p>Biometric consent is optional and does not enroll a face. Contact your administrator if you suspect unauthorized account access.</p></div>}<div className="settings-row"><div><b>System status</b><p className="muted">Live API, database and detector checks.</p></div><div className="consent-control"><strong className={`health-label ${apiStatus}`}>API: {apiStatus}</strong><strong className={`health-label ${databaseStatus}`}>Database: {databaseStatus}</strong><strong className={`health-label ${detectorStatus}`}>OpenCV worker: {detectorStatus}</strong></div></div><div className="settings-row"><div><b>API endpoint</b><p className="muted">Connected service</p></div><code>{API}</code></div><div className="settings-row"><div><b>Current browser session</b><p className="muted">View signed-in devices and revoke sessions you no longer recognize. Signing out revokes this device session.</p></div><button className="secondary" onClick={()=>logout()}>Sign out this device</button></div><div className="settings-row"><div><b>Signed-in devices</b><p className="muted">Review active sessions and remotely sign out devices. Current device is marked.</p></div><div className="session-list">{sessionsBusy?<small>Loading sessions…</small>:sessions.length===0?<small>No active sessions found.</small>:sessions.map(session=><div className="session-item" key={session.id}><div><b>{session.current?"This device":"Other device"}</b><small>{session.user_agent||"Unknown browser"} · {session.ip_address||"IP unavailable"}</small><small>Last active {new Date(session.last_seen_at).toLocaleString()} · Expires {new Date(session.expires_at).toLocaleString()}</small></div><button className="secondary compact" onClick={()=>revokeSession(session.id).catch(err=>setPrivacyMessage(err instanceof Error?err.message:"Could not revoke session."))}>Revoke</button></div>)}</div></div><div className="settings-row"><div><b>Export your data</b><p className="muted">Download your profile, analysis history, security events and consent status as JSON.</p></div><button className="secondary" onClick={()=>exportPersonalData().catch(err=>setPrivacyMessage(err instanceof Error?err.message:"Export failed."))}>Download data ↓</button></div><div className="settings-row"><div><b>Delete account and data</b><p className="muted">Permanently delete your account and associated history. This cannot be undone.</p></div><div className="profile-edit"><input type="password" value={deletePassword} onChange={e=>setDeletePassword(e.target.value)} placeholder="Confirm current password" aria-label="Current password for account deletion"/><input value={deleteConfirm} onChange={e=>setDeleteConfirm(e.target.value)} placeholder="Type DELETE MY ACCOUNT" aria-label="Account deletion confirmation"/><button className="secondary danger" disabled={deleteBusy||deleteConfirm!=="DELETE MY ACCOUNT"||!deletePassword} onClick={deletePersonalAccount}>{deleteBusy?"Deleting…":"Permanently delete account"}</button>{privacyMessage&&<small>{privacyMessage}</small>}</div></div></section></>}</div><footer className="footer"><span>SMARTBRAIN © 2026</span><span>Built for responsible computer vision <b>✳</b></span></footer></main></div>;
}
function ActivityList({items}:{items:Array<{label:string;detail:string;time:string}>}) {
  if(!items.length) return <div className="empty-state"><span>◷</span><b>No activity yet</b><p>Your completed image analyses will appear here.</p></div>;
  return <div className="activity-list">{items.map((item,i)=><div className="activity-row" key={i}><span className="activity-icon">◎</span><div><b>{item.label}</b><small>{item.detail}</small></div><time>{new Date(item.time).toLocaleTimeString([],{hour:"2-digit",minute:"2-digit"})}</time></div>)}</div>;
}
export default App;
