import { FormEvent, useEffect, useMemo, useState } from "react";

type Profile = { id:number; name:string; email:string; entries:number; joined:string };
type Face = { top_row:number; left_col:number; bottom_row:number; right_col:number };
type Detection = { provider:string; faces_detected:number; faces:Face[] };
const API = (import.meta.env.VITE_API_URL || "http://localhost:8080").replace(/\/$/, "");
const dateLabel = (value:string) => new Date(value).toLocaleDateString(undefined,{month:"short",day:"numeric",year:"numeric"});
function App() {
  const [token,setToken] = useState(() => localStorage.getItem("smartbrain_token") || "");
  const [profile,setProfile] = useState<Profile|null>(null);
  const [authMode,setAuthMode] = useState<"login"|"register">("login");
  const [page,setPage] = useState("Overview");
  const [busy,setBusy] = useState(false);
  const [error,setError] = useState("");
  const [notice,setNotice] = useState("");
  const [name,setName] = useState("");
  const [email,setEmail] = useState("");
  const [password,setPassword] = useState("");
  const [imageURL,setImageURL] = useState("");
  const [result,setResult] = useState<Detection|null>(null);
  const [recent,setRecent] = useState<Array<{label:string;detail:string;time:string}>>([]);
  const firstName = useMemo(()=>profile?.name?.split(" ")[0] || "there",[profile]);
  async function request<T>(path:string,init:RequestInit={}) {
    const headers = new Headers(init.headers); headers.set("Content-Type","application/json");
    if(token) headers.set("Authorization",`Bearer ${token}`);
    const response = await fetch(`${API}${path}`,{...init,headers});
    const body = await response.json().catch(()=>({}));
    if(!response.ok) throw new Error(body.error || `Request failed (${response.status})`);
    return body as T;
  }
  async function loadHistory() {
    const data=await request<{events:Array<{id:number;provider:string;status:string;created_at:string}>}>("/api/v1/recognitions");
    setRecent(data.events.map(event=>({label: event.provider==="opencv"?"Face detection":event.provider, detail:event.status==="completed"?"Analysis completed":"Analysis status: "+event.status, time:event.created_at})));
  }
  async function loadProfile(currentToken=token) {
    const headers = new Headers(); headers.set("Authorization",`Bearer ${currentToken}`);
    const response=await fetch(`${API}/api/v1/profile`,{headers});
    if(!response.ok) throw new Error("Your session expired. Please sign in again.");
    setProfile(await response.json() as Profile);
  }
  useEffect(()=>{ if(token) Promise.all([loadProfile(),loadHistory()]).catch(()=>{localStorage.removeItem("smartbrain_token");setToken("");setProfile(null);}); },[]);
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
    e.preventDefault(); setBusy(true); setError(""); setNotice(""); setResult(null);
    try {
      const data=await request<Detection>("/api/v1/recognitions",{method:"POST",body:JSON.stringify({image_url:imageURL})});
      setResult(data);
      setNotice("Analysis completed.");
      await Promise.all([loadProfile(),loadHistory()]);
    } catch(err){setError(err instanceof Error?err.message:"Could not analyze this image.");}
    finally{setBusy(false);}
  }
  function logout(){localStorage.removeItem("smartbrain_token");setToken("");setProfile(null);setResult(null);setPage("Overview");}
  if(!token || !profile) return <main className="auth-shell"><div className="auth-art"><div className="brand"><span className="brand-mark">S</span> smartbrain</div><div className="art-copy"><span className="eyebrow">FACE INTELLIGENCE WORKSPACE</span><h1>See clearly.<br/><em>Understand responsibly.</em></h1><p>A focused workspace for consent-first face analysis, built with open tools and transparent controls.</p><div className="art-orbit"><div className="orbit-ring ring-one"/><div className="orbit-ring ring-two"/><div className="orbit-core"><span>SB</span></div><i className="orbit-dot dot-one"/><i className="orbit-dot dot-two"/></div></div><span className="art-foot">PRIVATE BY DESIGN · BUILT FOR CONTROL</span></div><section className="auth-panel"><div className="auth-card"><span className="eyebrow">YOUR WORKSPACE</span><h2>{authMode==="login"?"Welcome back":"Create your account"}</h2><p className="muted">{authMode==="login"?"Sign in to continue to SmartBrain.":"Start with a secure personal workspace."}</p><form onSubmit={authenticate} className="stack">{authMode==="register"&&<label>Full name<input value={name} onChange={e=>setName(e.target.value)} placeholder="Your name" required minLength={2}/></label>}<label>Email address<input type="email" value={email} onChange={e=>setEmail(e.target.value)} placeholder="you@example.com" required/></label><label>Password<input type="password" value={password} onChange={e=>setPassword(e.target.value)} placeholder="At least 8 characters" minLength={8} required/></label>{error&&<div className="alert error">{error}</div>}<button className="primary full" disabled={busy}>{busy?"Please wait…":authMode==="login"?"Sign in":"Create workspace"} <span>↗</span></button></form><p className="switch-auth">{authMode==="login"?"New to SmartBrain?":"Already have an account?"} <button onClick={()=>{setAuthMode(authMode==="login"?"register":"login");setError("");}}>{authMode==="login"?"Create an account":"Sign in"}</button></p><div className="privacy-note"><span>◇</span> Use only images you have permission to process. Face data is sensitive.</div></div></section></main>;
  const nav=[["Overview","⌂"],["Face analysis","◎"],["Activity","↗"],["Settings","⚙"]];
  return <div className="app-shell"><aside className="sidebar"><div className="brand"><span className="brand-mark">S</span> smartbrain</div><div className="workspace-label">WORKSPACE</div><nav>{nav.map(([label,icon])=><button key={label} className={page===label?"nav-item active":"nav-item"} onClick={()=>setPage(label)}><span>{icon}</span>{label}{label==="Face analysis"&&<b className="nav-live"/>}</button>)}</nav><div className="side-bottom"><div className="side-tip"><span className="tip-icon">✳</span><strong>Privacy first</strong><p>Process only images with appropriate consent and a lawful basis.</p></div><button className="user-chip" onClick={logout}><span className="avatar">{profile.name.slice(0,1).toUpperCase()}</span><span className="user-meta"><b>{profile.name}</b><small>{profile.email}</small></span><span className="logout">↗</span></button></div></aside><main className="main-area"><header className="topbar"><div><span className="crumb">Workspace /</span> <b>{page}</b></div><div className="top-right"><span className="status"><i/> Systems ready</span><span className="avatar small">{profile.name.slice(0,1).toUpperCase()}</span></div></header><div className="content">{error&&<div className="alert error">{error}</div>}{notice&&<div className="alert success">{notice}</div>}{page==="Overview"&&<><div className="page-heading"><div><span className="eyebrow">YOUR OVERVIEW</span><h1>Good day, {firstName}<span className="wave">✳</span></h1><p className="muted">A clear view of your face-analysis workspace.</p></div><button className="primary" onClick={()=>setPage("Face analysis")}>New analysis <span>↗</span></button></div><div className="metric-grid"><article className="metric-card"><div className="metric-top"><span>Total analyses</span><span className="metric-icon">◎</span></div><strong>{profile.entries}</strong><small>All-time completed requests</small></article><article className="metric-card"><div className="metric-top"><span>Workspace status</span><span className="metric-icon green">✓</span></div><strong className="metric-word">Active</strong><small>Your account is ready to use</small></article><article className="metric-card"><div className="metric-top"><span>Member since</span><span className="metric-icon">◷</span></div><strong className="metric-date">{dateLabel(profile.joined)}</strong><small>Personal workspace</small></article></div><div className="section-heading"><div><h2>Get started</h2><p className="muted">Choose what you want to do next.</p></div><span className="section-count">01 — 02</span></div><div className="action-grid"><button className="action-card" onClick={()=>setPage("Face analysis")}><span className="action-icon">◎</span><span className="action-kicker">ANALYSIS</span><strong>Detect faces in an image</strong><p>Submit a public HTTPS image URL and inspect face regions detected by OpenCV.</p><span className="action-link">Open face analysis ↗</span></button><div className="action-card muted-card"><span className="action-icon">⌁</span><span className="action-kicker">COMING NEXT</span><strong>Identity matching</strong><p>Enrollment and matching against a consented identity gallery are not implemented yet.</p><span className="action-link disabled-link">Not available yet</span></div></div><div className="section-heading"><div><h2>Recent activity</h2><p className="muted">Activity in this browser session.</p></div><button className="text-button" onClick={()=>setPage("Activity")}>View activity ↗</button></div><ActivityList items={recent}/></>}{page==="Face analysis"&&<><div className="page-heading"><div><span className="eyebrow">OPEN-CV ENGINE</span><h1>Face analysis</h1><p className="muted">Locate face regions in an image. This does not identify a person.</p></div><span className="engine-pill"><i/> OPENCV DETECTOR</span></div><div className="analysis-layout"><section className="panel analysis-panel"><div className="panel-heading"><div><h2>Analyze an image</h2><p>Enter a public HTTPS image URL to begin.</p></div><span className="step-number">01</span></div><form onSubmit={detect} className="stack"><label>Image URL<input type="url" value={imageURL} onChange={e=>setImageURL(e.target.value)} placeholder="https://example.com/image.jpg" required/></label><div className="helper-box"><span>ⓘ</span><p>For now, the detector accepts public HTTPS image URLs only. Do not submit private, sensitive, or non-consensual images.</p></div><button className="primary" disabled={busy}>{busy?"Analyzing image…":"Run face detection"} <span>↗</span></button></form>{result&&<div className="result-box"><div className="result-head"><span className="result-check">✓</span><div><b>Analysis complete</b><small>OpenCV face detector</small></div><strong>{result.faces_detected} found</strong></div>{result.faces.length>0?<div className="face-list">{result.faces.map((face,i)=><div className="face-row" key={i}><span>Face region {i+1}</span><code>{Math.round(face.left_col*100)}%, {Math.round(face.top_row*100)}% · {Math.round((face.right_col-face.left_col)*100)}% × {Math.round((face.bottom_row-face.top_row)*100)}%</code></div>)}</div>:<p className="muted result-empty">No face regions were detected in this image.</p>}</div>}</section><aside className="panel info-panel"><span className="info-symbol">✳</span><span className="eyebrow">WHAT THIS DOES</span><h3>Detection, not identification.</h3><p>SmartBrain currently locates face-shaped regions using an OpenCV Haar-cascade model. It does not recognize names, verify identities, or compare people.</p><div className="info-divider"/><b>Before you submit</b><ul><li>Obtain informed consent.</li><li>Use a public HTTPS image.</li><li>Avoid decisions based solely on automated output.</li></ul></aside></div></>}{page==="Activity"&&<><div className="page-heading"><div><span className="eyebrow">WORKSPACE LOG</span><h1>Activity</h1><p className="muted">Recent actions recorded in this browser session.</p></div></div><section className="panel"><ActivityList items={recent}/></section></>}{page==="Settings"&&<><div className="page-heading"><div><span className="eyebrow">ACCOUNT</span><h1>Settings</h1><p className="muted">Your SmartBrain workspace details.</p></div></div><section className="panel settings-panel"><div className="settings-row"><div><b>Profile</b><p className="muted">Your account information</p></div><div><strong>{profile.name}</strong><small>{profile.email}</small></div></div><div className="settings-row"><div><b>API endpoint</b><p className="muted">Connected service</p></div><code>{API}</code></div><div className="settings-row"><div><b>Session</b><p className="muted">Signed in with a 24-hour bearer token</p></div><button className="secondary" onClick={logout}>Sign out</button></div></section></>}</div><footer className="footer"><span>SMARTBRAIN © 2026</span><span>Built for responsible face analysis <b>✳</b></span></footer></main></div>;
}
function ActivityList({items}:{items:Array<{label:string;detail:string;time:string}>}) {
  if(!items.length) return <div className="empty-state"><span>◷</span><b>No activity yet</b><p>Your completed image analyses will appear here.</p></div>;
  return <div className="activity-list">{items.map((item,i)=><div className="activity-row" key={i}><span className="activity-icon">◎</span><div><b>{item.label}</b><small>{item.detail}</small></div><time>{new Date(item.time).toLocaleTimeString([],{hour:"2-digit",minute:"2-digit"})}</time></div>)}</div>;
}
export default App;
