//! One process-local session. Exclusive access serializes authorized state changes.
mod provider;
pub use provider::from_env;
use crate::{phase3::*,semantic::dominant_axis,tokenize};
use serde::Serialize;
use std::{collections::{HashMap,VecDeque},sync::Arc,time::Duration};

#[derive(Serialize,Debug)]
pub struct Decision {pub route:&'static str,pub reason:&'static str,pub output:String,pub cache_hit:bool}
impl Decision {fn block(reason:&'static str)->Self{Self{route:"block",reason,output:String::new(),cache_hit:false}}}
#[derive(Serialize,Clone,Debug)]
pub struct Message {pub input:String,pub output:String,pub axis:u8}
pub type Provider = dyn Fn(&GateContext,&[&Message],&str)->Result<String,String> + Send + Sync;
pub type Tool = dyn Fn(&GateContext,&str)->Result<String,String> + Send + Sync;
#[derive(Default)]
pub struct Registry {tools:HashMap<String,Arc<Tool>>, inspect:bool}
impl Registry {
    pub fn with_inspect()->Self { Self{inspect:true,..Self::default()} }
    pub fn register(&mut self,name:&str,tool:Arc<Tool>)->Result<(), &'static str>{
        if name.is_empty() || name.len()>64 || !name.as_bytes()[0].is_ascii_lowercase() || !name.bytes().all(|c|c.is_ascii_lowercase() || c.is_ascii_digit() || b"-_".contains(&c)){return Err("invalid tool name")}
        if self.inspect && name=="inspect" {return Err("reserved tool")} if let Some(old)=self.tools.get(name){return if Arc::ptr_eq(old,&tool){Ok(())}else{Err("duplicate tool")}}
        self.tools.insert(name.into(),tool);Ok(())
    }
    fn run(&self,ctx:&GateContext,name:&str,input:&str)->Result<String,String>{
        let child=ctx.bounded_child(Duration::from_secs(5)); if child.is_cancelled(){return Err("cancelled".into())}
        let out=if self.inspect && name=="inspect" {
            #[derive(Serialize)] struct Inspect{tokens:Vec<u32>,axis:u8,axis_name:&'static str}
            let tokens=tokenize(input).tokens;let (axis,name)=dominant_axis(&tokens);
            serde_json::to_string(&Inspect{tokens,axis,axis_name:name.as_str()}).map_err(|_|"inspect error".into())
        } else {self.tools.get(name).ok_or("unknown tool")?(&child,input)};
        let expired=child.is_cancelled();child.cancel();if expired{Err("cancelled".into())}else{out}
    }
}
#[derive(Clone,Copy)]
pub struct Limits {pub history:usize,pub context:usize,pub cache:usize}
impl Default for Limits {fn default()->Self{Self{history:64,context:16,cache:256}}}
pub struct Runtime {limits:Limits,classifier:Option<Arc<dyn SafetyClassifier>>,provider:Option<Box<Provider>>,registry:Option<Registry>,history:VecDeque<Message>,keys:VecDeque<String>, cache:HashMap<String,String>}
impl Default for Runtime {fn default()->Self{Self::new(Limits::default(),None,None,Some(Registry::with_inspect()))}}
fn select(h:&VecDeque<Message>,axis:u8,limit:usize)->Vec<&Message>{
    let n=limit.min(h.len());let mut same=h.iter().filter(|m|m.axis==axis).take(n).count();let mut other=n-same;
    let mut out:Vec<_>=h.iter().rev().filter(|m|{let quota=if m.axis==axis{&mut same}else{&mut other};if *quota>0{*quota-=1;true}else{false}}).take(n).collect();out.reverse();out
}
impl Runtime {
    pub fn new(limits:Limits,classifier:Option<Arc<dyn SafetyClassifier>>,provider:Option<Box<Provider>>,registry:Option<Registry>)->Self{Self{limits,classifier,provider,registry,history:Default::default(),keys:Default::default(),cache:Default::default()}}
    pub fn turn(&mut self,ctx:&GateContext,input:&str,tool:&str)->Decision{
        let gate=proactive_tokenize_gated(ctx,input,self.classifier.clone());if ctx.is_cancelled(){return Decision::block("cancelled")}
        if gate.route==Route::Block{return Decision::block(gate.reason)}
        let Some(record)=gate.record.filter(|_|gate.safety==SafetyVerdict::Allow) else{return Decision::block("invalid_gate")};let axis=record.semantic_axis.dominant_axis;
        let mut hit=false;let mut cacheable=false;
        let out=match gate.route {
            Route::Vre=>{let Some(reg)=&self.registry else{return Decision::block("registry_missing")};let tool=if tool.is_empty(){"inspect"}else{tool};cacheable=self.limits.cache>0 && reg.inspect && tool=="inspect";
                if let Some(val)=cacheable.then(||self.cache.get(input)).flatten(){hit=true;Ok(val.clone())}else{reg.run(ctx,tool,input)}},
            Route::Llm=>{let Some(p)=&self.provider else{return Decision::block("provider_missing")};p(ctx,&select(&self.history,axis,self.limits.context),input)},Route::Block=>unreachable!()};
        if ctx.is_cancelled(){return Decision::block("cancelled")}
        let Ok(output)=out else{return Decision::block(if gate.route==Route::Llm{"provider_error"}else{"tool_error"})};
        if cacheable && !hit {if self.keys.len()==self.limits.cache {self.cache.remove(&self.keys.pop_front().unwrap());}self.keys.push_back(input.into());self.cache.insert(input.into(),output.clone());}
        if self.limits.history>0{if self.history.len()==self.limits.history{self.history.pop_front();}self.history.push_back(Message{input:input.into(),output:output.clone(),axis});}
        Decision{route:gate.route.as_str(),reason:gate.reason,output,cache_hit:hit}
    }
}
