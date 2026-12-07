//! Optional direct JSON/HTTPS adapters. Never include remote data or secrets in errors.
use super::*;
use reqwest::{Client, Url};
use serde::{Deserialize,de::DeserializeOwned};
use std::{env,net::{IpAddr,SocketAddr},sync::atomic::{AtomicUsize,Ordering},time::Instant};
const BAD:&str="invalid provider response";
const MAX_BODY:usize=1<<20;
fn setting(key:&str)->Result<Option<String>,String>{match env::var(format!("HERMES_GO_{key}")){Ok(v)=>Ok(Some(v)),Err(env::VarError::NotPresent)=>Ok(None),Err(_)=>Err(format!("invalid HERMES_GO_{key}"))}}
// Positive Go duration components. Compute fractional nanoseconds without floats.
fn duration(raw:&str)->Option<Duration>{
    let mut s=raw.strip_prefix('+').unwrap_or(raw);let mut total=0u64;
    while !s.is_empty(){let n=s.find(|c:char|!c.is_ascii_digit()).unwrap_or(s.len());let (whole,rest)=s.split_at(n);s=rest;
        let mut frac="";if let Some(t)=s.strip_prefix('.') {let n=t.find(|c:char|!c.is_ascii_digit()).unwrap_or(t.len());(frac,s)=t.split_at(n);}
        if whole.is_empty() && frac.is_empty(){return None}
        let (suffix,unit)=[("ns",1u64),("us",1000),("µs",1000),("μs",1000),("ms",1_000_000),("s",1_000_000_000),("m",60_000_000_000),("h",3_600_000_000_000)].into_iter().find(|(u,_)|s.starts_with(u))?;s=&s[suffix.len()..];
        let w=if whole.is_empty(){0}else{whole.parse::<u64>().ok()?};let f=frac.bytes().rev().fold(0,|a,b|((b-b'0') as u64*unit+a)/10);total=total.checked_add(w.checked_mul(unit)?)?.checked_add(f)?;
    }
    (1..=120_000_000_000).contains(&total).then(||Duration::from_nanos(total))
}
fn endpoint_url(raw:&str)->Result<Url,&'static str>{
    let bad="invalid provider endpoint";
    if raw.contains(['?','#','\\']) || raw.chars().any(char::is_control) || raw.trim()!=raw{return Err(bad)}
    let (_,rest)=raw.split_once("://").ok_or(bad)?;let authority=rest.split('/').next().unwrap_or("");
    if authority.is_empty() || authority.contains('@'){return Err(bad)}
    let url=Url::parse(raw).map_err(|_|bad)?;if !url.has_host(){return Err(bad)}
    if url.scheme()=="https"{return Ok(url)}
    // Check the literal authority, not WHATWG's normalized numeric hostname.
    let ip=authority.parse::<SocketAddr>().map(|v|v.ip()).ok().or_else(||authority.trim_start_matches('[').trim_end_matches(']').parse::<IpAddr>().ok());
    if url.scheme()=="http" && ip.is_some_and(|i|i.is_loopback()){Ok(url)}else{Err(bad)}
}
struct Endpoint {url:Url,tokens:Vec<String>,cursor:AtomicUsize,client:Client,timeout:Duration,executor:tokio::runtime::Runtime}
impl Endpoint {
    fn load(kind:&str,timeout:Duration)->Result<Option<Self>,String>{
        let raw=setting(&format!("{kind}_URL"))?.unwrap_or_default();if raw.is_empty(){return Ok(None)}let url=endpoint_url(&raw)?;
        let raw=setting(&format!("{kind}_TOKENS"))?.unwrap_or_default();let mut tokens=Vec::new();if !raw.is_empty(){for token in raw.split(','){let base=token.trim_end_matches('=');if base.is_empty() || !base.bytes().all(|b|b.is_ascii_alphanumeric() || b"._~+/-".contains(&b)){return Err("invalid bearer credential pool".into())} tokens.push(token.to_owned())}}
        let client=Client::builder().no_proxy().redirect(reqwest::redirect::Policy::none()).retry(reqwest::retry::never()).http1_only().connect_timeout(Duration::from_secs(5)).build().map_err(|_|"provider unavailable")?;
        let executor=tokio::runtime::Builder::new_current_thread().enable_all().build().map_err(|_|"provider unavailable")?;
        Ok(Some(Self{url,tokens,cursor:AtomicUsize::new(0),client,timeout,executor}))
    }
    fn post<T:Serialize,R:DeserializeOwned>(&self,ctx:&GateContext,payload:&T)->Result<R,String>{
        let child=ctx.bounded_child(self.timeout);if child.is_cancelled(){return Err("cancelled".into())}
        let mut req=self.client.post(self.url.clone()).header("Accept","application/json").json(payload);
        if !self.tokens.is_empty(){let i=self.cursor.fetch_add(1,Ordering::Relaxed)%self.tokens.len();req=req.bearer_auth(&self.tokens[i]);}
        let mut exchange=Box::pin(async {
            let mut resp=req.send().await.map_err(|_|BAD)?;
            if resp.status()!=200 || resp.headers().iter().map(|(k,v)|k.as_str().len()+v.len()+4).sum::<usize>()>32768{return Err(BAD)}
            let mt=resp.headers().get("content-type").and_then(|v|v.to_str().ok()).and_then(|s|s.parse::<mime::Mime>().ok());if !mt.is_some_and(|m|m.essence_str()=="application/json"){return Err(BAD)}
            let mut data=Vec::new();while let Some(chunk)=resp.chunk().await.map_err(|_|BAD)?{if chunk.len()>MAX_BODY-data.len(){return Err(BAD)}data.extend_from_slice(&chunk);}
            if data.iter().copied().find(|b|!b.is_ascii_whitespace())!=Some(b'{'){return Err(BAD)}
            serde_json::from_slice(&data).map_err(|_|BAD)
        });
        self.executor.block_on(async{loop{if child.is_cancelled(){return Err("cancelled".into())}let left=child.deadline().unwrap().saturating_duration_since(Instant::now());
            if let Ok(result)=tokio::time::timeout(left.min(Duration::from_millis(10)),&mut exchange).await {if child.is_cancelled(){return Err("cancelled".into())}return result.map_err(String::from)}
        }})
    }
}
#[derive(Deserialize)] #[serde(deny_unknown_fields)] struct Verdict{verdict:String}
#[derive(Deserialize)] #[serde(deny_unknown_fields)] struct Answer{output:String}
#[derive(Serialize)]struct Query<'a>{input:&'a str}
#[derive(Serialize)]struct Reason<'a>{input:&'a str,history:&'a [&'a Message]}
impl SafetyClassifier for Endpoint{fn classify(&self,ctx:&GateContext,input:&str)->Result<SafetyVerdict,String>{let v:Verdict=self.post(ctx,&Query{input})?;match v.verdict.as_str(){"allow"=>Ok(SafetyVerdict::Allow),"deny"=>Ok(SafetyVerdict::Deny),_=>Err(BAD.into())}}}
pub fn from_env()->Result<Runtime,String>{
    let mut limits=Limits::default();for(key,v)in[("HISTORY_LIMIT",&mut limits.history),("CONTEXT_LIMIT",&mut limits.context),("CACHE_LIMIT",&mut limits.cache)]{if let Some(raw)=setting(key)?{*v=raw.parse().ok().filter(|n|(1..=65536).contains(n)).ok_or_else(||format!("invalid HERMES_GO_{key}"))?;}}
    let timeout=duration(&setting("TIMEOUT")?.unwrap_or_else(||"10s".into())).ok_or("invalid HERMES_GO_TIMEOUT")?;
    let safety=Endpoint::load("SAFETY",timeout)?.map(|p|Arc::new(p) as Arc<dyn SafetyClassifier>);
    let reason=Endpoint::load("REASONING",timeout)?.map(|p|Box::new(move|ctx:&GateContext,history:&[&Message],input:&str|{let a:Answer=p.post(ctx,&Reason{input,history})?;if a.output.trim().is_empty(){Err(BAD.into())}else{Ok(a.output)}}) as Box<Provider>);
    Ok(Runtime::new(limits,safety,reason,Some(Registry::with_inspect())))
}
