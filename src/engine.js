(()=>{
if(window.__bougai||!['tesaguridesu.com','127.0.0.1'].includes(location.hostname)||!location.pathname.startsWith('/games/fiftieth-floor'))return;
const B=window.__bougai={ready:false,error:'',run:()=>false,state:()=>({ready:B.ready,error:B.error})};
const base='/games/fiftieth-floor/';
(async()=>{
 let S=null,rev='';
 
 const X=await window.__bgChars(base,()=>S).catch(e=>{B.charError=String(e.message||e);return null;});
 const [{LiftSimulation:L,VERSION,makeRoute},A,C,{corridorKey}]=await Promise.all(['simulation.js','atmosphere.js','cast.js','corridor-space.js'].map(f=>import(base+f)));
 const P=L.prototype;
 // 音量：BGMと、それ以外（効果音）の間に1つずつ音量を足す。1が元の大きさ
 const VO={bgm:1,se:1},auds=new Set();
 await import(base+'audio.js').then(({LiftAudio})=>{
  const Q=LiftAudio.prototype,q={unlock:Q.unlock,update:Q.update,play:Q.play};
  const wire=a=>{
   if(!a.ctx||!a.music||!a.motor||a.bgSe)return;
   const mk=v=>{const g=a.ctx.createGain();g.gain.value=v;g.connect(a.master);return g;};
   a.bgMu=mk(VO.bgm);a.bgSe=mk(VO.se);
   a.music.disconnect();a.music.connect(a.bgMu);a.motor.disconnect();a.motor.connect(a.bgSe);auds.add(a);
  };
  Q.unlock=function(){const r=q.unlock.call(this);wire(this);return r;};
  Q.update=function(s){wire(this);return q.update.call(this,s);};
  Q.play=function(...x){const m=this.master;if(this.bgSe)this.master=this.bgSe;try{return q.play.apply(this,x);}finally{this.master=m;}};
 }).catch(()=>{});
 const vol=v=>Math.max(0,Math.min(150,Math.round(Number(v))||0))/100;
 B.setSound=(bgm,se)=>{VO.bgm=vol(bgm);VO.se=vol(se);for(const a of auds){a.bgMu.gain.setTargetAtTime(VO.bgm,a.ctx.currentTime,.03);a.bgSe.gain.setTargetAtTime(VO.se,a.ctx.currentTime,.03);}};
 for(const k of ['update','step','close','emit','stop','blockVisitor','advanceVisitor'])if(typeof P[k]!=='function')throw Error('ゲームの作りが変わりました: '+k);
 const o={update:P.update,step:P.step,close:P.close,emit:P.emit,reset:P.reset,start:P.start};
 const T={fast:0,slow:0,jam:0,dark:0,flip:0,barrier:0};
 const later=[];
 const count={dead:0,clear:0,saved:0};
 let queue=[],giants=0,snap=0,reopen=0,triple=0,presses=0,pressAt=0,gap=0,born=0,bornFloor=0,uid=0;
 let pry=[],mash=null,pryAt=-1,rollAt=-1,hitRoll=false; // 扉のこじ開け：ギフトの分（回数・秒・くれた人。0は自動）、今の力くらべ、起きた階、くじを引いた階
 let PC={on:true,base:10,rate:'mid',add:2,each:{}};
 let RM=1,reAt=-1,reN=0,early=false; // 扉がまた開く：1つの階での上限、その階で開き直した回数、開き切る前に押された「閉」
 // 起きやすさ：50階での割合と1階での割合。下の階ほど増える
 const RATE={low:[.03,.25],mid:[.05,.5],high:[.1,.8]};
 const chance=f=>{const [a,b]=RATE[PC.rate]||RATE.mid;return PC.on?a+(b-a)*Math.max(0,Math.min(1,(50-f)/49)):0;};
 const pick=a=>a[Math.floor(Math.random()*a.length)];
 const live=()=>S?.state==='playing';
 const isGiant=v=>v?.kind==='boilerman';
 // The renderer prepares models again when the route object changes.
 const touch=()=>{S.route=new Map(S.route);};
 const target=()=>Math.ceil(S.position-1e-6)-1;
 const clearFx=()=>{for(const k in T)T[k]=0;queue=[];giants=snap=reopen=triple=presses=stock=0;later.length=0;bornFloor=-1;pry=[];mash=null;pryAt=rollAt=reAt=-1;reN=0;early=false;};
 // 増えた階：ゲームの中の階は50までなので、足りない分をここに持ち、下に着く前に上へつなぐ
 let E=0;
 B.extra=()=>E;
 const more=n=>{const k=Math.min(n,999-Math.ceil(S.position)-E);if(k<1)return 0;E+=k;return k;};
 function lap(){
  if(E<1||S.phase!=='travel'||S.position!==S.floor||!(S.floor<=2||S.floor<=6&&!S.visitors.length))return;
  const max=Math.min(E,48-S.floor);let k=max;while(k>max/2&&corridorKey(S.floor+k)!==corridorKey(S.floor))k--;if(k<=max/2)k=max;
  E-=k;S.floor+=k;S.position+=k;S.visitors=[];S.encounterStarted=false;
  S.route=makeRoute(Math.floor(Math.random()*4294967296),S.lastAmbushHall);
 }
 // 1つの階に出せる敵の上限（パネルで決める）。人は別に3人まで
 let EM=3,saved=0;
 let stock=0,amount=0,span=0,cnt=1; // 連打を手伝う：次のこじ開けまでためておく数、今回の数
 let by=''; // 今の妨害をくれた人
 function spawn(kind,from=''){
  const id='g'+(++uid),t=S.openTime;let v;
  if(kind.startsWith('char:')){v=X?.visitor(kind.slice(5),t);if(!v)return;if(v.kind==='human'&&S.rescued.length>=15)return;}
  else if(kind==='human')v={kind:'human',look:Math.floor(Math.random()*10),rushed:true,delay:t+.1,duration:2.6,startDepth:4.8,lane:pick([-.3,.25])};
  else if(kind==='mimic')v={kind:'mimic',anomaly:pick(C.PAINTED_MIMICS),look:Math.floor(Math.random()*2),delay:t+.1,duration:3,lane:pick([-.35,.35])};
  else if(kind==='runner')v={kind:'runner',look:6,pursuing:true,delay:t+.2,duration:2.6};
  else{
   const archetype=C.ENTITY_TYPES.includes(kind)?kind:pick(C.ENTITY_TYPES);
   v={kind:'entity',archetype,look:Math.floor(Math.random()*2),pursuing:true,startDepth:13,delay:t+.2,duration:3.2,lane:C.ENTITY_ART[archetype].wide?0:pick([-.5,0,.5])};
  }
  // 上限を増やしたときは、廊下の幅いっぱいに散らす（右の壁のほうが近い）
  if(EM>3&&v.kind!=='human')v.lane=v.archetype&&C.ENTITY_ART[v.archetype]?.wide?Math.random()*.5-.35:born*.618%1*1.4-.95;
  S.visitors.push({...v,id,by:from,progress:0,entered:false,rejected:false,gaitPhase:0});
  touch();
 }
 function forceStop(){
  if(!['depart','travel'].includes(S.phase))return;
  const t=target();
  if(t<=1||S.position-t<.2)return;
  const here=S.route.get(t);
  if(giants&&!(here?.length)){
   giants--;touch();
   S.route.set(t,[{kind:'boilerman',look:0,lane:-.3,startDepth:6.45,delay:2,duration:1.5,solo:true}]);
  }else if(queue.length&&!here){touch();S.route.set(t,[]);}
 }
 function runQueue(){
  if(!queue.length||!S.encounterStarted||!['open','opening'].includes(S.phase)||isGiant(S.visitors[0]))return;
  if(bornFloor!==S.arrivedAt){bornFloor=S.arrivedAt;born=saved=0;gap=0;}
  if(gap>0)return;
  const i=queue.findIndex(q=>isHuman(q.k)?saved<3:born<EM);if(i<0)return;
  const q=queue.splice(i,1)[0];spawn(q.k,q.by);if(isHuman(q.k))saved++;else born++;
  // 多いほど間をつめ、扉が閉まる前に出そろうようにする
  gap=Math.min(.55,1.65/EM);
 }
 // ---- 扉のこじ開け：閉めた扉を化け物が開けにくる。「閉」の連打で押し返す ----
 // 化け物の名前と力（連打の数が何倍か）。追加したキャラは1倍
 const POWER={zombie:['よろよろゾンビ',.7],crawler:['はいずり',.7],mimic:['偽物',.8],anomaly:['白い人',1],'red-woman':['赤い服の女',1],'mirror-face':['顔なしスーツ',1],'sack-head':['袋かぶり',1.2],'back-bent':['そりかえり',1.2],'split-face':['顔われ',1.3],'moth-host':['ガの怪物',1.3],runner:['全力ダッシュ',1.3],'many-eyes':['目だらけ',1.5],hasshaku:['帽子の女',1.5],'long-arms':['長い腕',2]};
 const kindOf=v=>v.char?'char:'+v.char.id:v.kind==='entity'?v.archetype:v.kind;
 const who=v=>v.char?v.char.name||'化け物':POWER[kindOf(v)]?.[0]||'化け物';
 // 必要な連打：パネルで決めた数があればそれ、なければ 基本×力
 const needOf=k=>PC.each[k]||Math.max(1,Math.round(PC.base*(k==='giant'?2:POWER[k]?.[1]||1)));
 const eachKey=e=>Object.keys(e).sort().map(k=>k+'='+e[k]).join(',');
 // こじ開けの最中にギフトで化け物が出たら、その力の分だけ連打を増やす（時間も同じだけ延ばす）
 const isHuman=k=>k==='human'||k.startsWith('char:')&&X?.info(k.slice(5))?.role==='human';
 function join(k){
  const a=k==='any'?pick(C.ENTITY_TYPES):k,p=Math.min(3,needOf(a)/PC.base);
  const n=PC.add?Math.max(1,Math.round(PC.add*p)):0;mash.need+=n;mash.plus+=n;mash.limit+=n*.35;
 }
 const pryable=()=>{const v=S.visitors[0];if(S.phase!=='closing'||S.door>=.02||pryAt===S.arrivedAt||isGiant(v)||v?.breach||v?.sideRoom)return false;
  if(rollAt!==S.arrivedAt){rollAt=S.arrivedAt;hitRoll=Math.random()<chance(S.floor+E);}
  return pry.length>0||hitRoll;};
 function startPry(){
  const g=pry.shift();let v=S.visitors.find(v=>v.kind!=='human'&&!v.entered);
  if(!v){spawn('any');v=S.visitors.at(-1);v.delay=S.openTime-v.duration*.6;v.lane=0;}
  for(const h of S.visitors)if(h!==v&&!h.entered&&!h.blocked){h.rejected=h.blocked=true;h.blockedAt=S.clock;}
  v.rejected=v.blocked=false;pryAt=S.arrivedAt;S.door=0;
  if(g?.by&&!v.by)v.by=g.by;
  const need=g?.n||needOf(kindOf(v));
  mash={v,who:(v.by?v.by+'さんの':'')+who(v),need,plus:0,hits:0,t:0,wait:0,kick:0,thud:0,grab:false,help:0,limit:g?.t||Math.max(2.5,need*.35)};
  if(stock){const n=stock;stock=0;assist(n);}
 }
 // ギフトの手伝い：押した数に足し、扉も少し押し返す
 function assist(n){const m=mash,k=Math.min(n,Math.max(0,m.need-m.hits));m.hits+=k;m.help+=k;m.kick=Math.min(.14,m.kick+.1);return k;}
 const thud=()=>{S.impact=.18;o.emit.call(S,'blocked',{kind:mash.v.kind});};
 function stepPry(dt){
  const m=mash,v=m.v,real=T.fast>0?dt/1.7:dt;
  S.clock+=dt;S.feedback=Math.max(0,S.feedback-dt);S.impact=Math.max(0,S.impact-dt);
  if(!m.grab){
   m.wait+=dt;S.openTime+=dt;S.advanceVisitor(v);
   if(v.progress>=.93||m.wait>3){m.grab=true;thud();}
   return;
  }
  if(m.hits>=m.need||T.barrier>0){
   mash=null;S.door=Math.min(S.door,.25);S.phaseTime=A.CLOSE_SECONDS*(1-Math.sqrt(S.door));S.blockVisitor(v);toast('押し返した！',true);return;
  }
  if(T.jam>0)return;
  m.t+=real;m.kick=Math.max(0,m.kick-real*.4);m.thud+=real;
  if(m.thud>1.1){m.thud=0;thud();}
  S.door=Math.max(.03,.06+.44*Math.min(1,m.t/m.limit)-m.kick);
  if(m.t>=m.limit){
   mash=null;v.progress=1;v.entered=true;S.attack=v;S.state='attacking';S.phaseTime=0;o.emit.call(S,'attack',{kind:v.kind});toast('押し負けた…');
  }
 }
 // 階の引き継ぎ：最後にいた階（足した階もふくむ。0は「なし」）を覚え、次はそこから始める。
 // すぐ下が1階だと何もせずに着いてしまうので、5階より下は5階から
 let K=0,KO=false,kset=false;
 B.setKeep=(on,floor)=>{KO=!!on;kset=true;if(floor>=0)K=Math.min(999,Math.floor(floor)||0);};
 const kept=()=>K?Math.max(5,K):0;
 P.start=function(...a){
  const was=this.state,r=o.start.apply(this,a),k=kept();
  if(this===S&&was==='title'&&this.state==='playing'&&KO&&k&&k!==50){
   E=Math.max(0,k-50);this.floor=this.position=Math.min(50,k);toast(k+'階から つづき');
  }
  return r;
 };
 P.reset=function(...a){const r=o.reset.apply(this,a);if(this===S){clearFx();E=0;}return r;};
 P.emit=function(type,d){
  if(type==='result'){
   if(d.won)count.clear++;else count.dead++;
   if(d.won)count.saved+=this.rescued.length;
   if(this===S&&d.won)K=0;
   queue.length=0;pry=[];stock=0;mash=null;for(const k in T)T[k]=0;
  }
  return o.emit.call(this,type,d);
 };
 P.close=function(){
  if(this.state==='playing'&&mash){
   if(mash.grab&&!(T.jam>0)){mash.hits++;mash.kick=Math.min(.14,mash.kick+.05);}
   this.feedback=.22;o.emit.call(this,'button');return false;
  }
  if(this.state==='playing'&&T.jam>0){o.emit.call(this,'button');return false;}
  // 開き直している途中の「閉」は覚えておき、開き切ったら閉める（何度も押さなくてよい）
  if(this.state==='playing'&&this.phase==='opening'&&reAt===this.arrivedAt)early=true;
  if(triple&&this.canClose){
   if(pressAt!==this.arrivedAt){pressAt=this.arrivedAt;presses=0;}
   if(++presses<3){this.feedback=.22;o.emit.call(this,'button');return false;}
   triple--;presses=0;
  }
  return o.close.call(this);
 };
 P.step=function(dt){
  S=this;
  if(this.state!=='playing')return o.step.call(this,dt);
  if(mash)return stepPry(dt);
  if(T.barrier>0)for(const v of this.visitors)if(v.kind!=='human'&&!v.rejected&&!v.entered&&v.progress>.9)this.blockVisitor(v);
  gap-=dt;forceStop();runQueue();X?.steps(S,(t,d)=>o.emit.call(this,t,d));
  if(snap&&this.canClose){snap--;o.close.call(this);}
  if(early&&!(T.jam>0)){if(reAt!==this.arrivedAt)early=false;else if(this.canClose){early=false;this.close();}}
  const closing=this.phase==='closing',door=this.door,time=this.phaseTime;
  if(closing&&T.slow>0){
   o.step.call(this,dt);
   if(this.phase==='closing'){
    this.phaseTime=time+dt*.4;
    this.door=this.solo?Math.max(0,1-this.phaseTime/A.CLOSE_SECONDS)**2:door-(door-this.door)*.4;
   }
  }else o.step.call(this,dt);
  if(reopen&&(reAt!==this.arrivedAt||reN<RM)&&pryAt!==this.arrivedAt&&this.phase==='closing'&&this.door<.4&&this.door>.06){
   reopen--;if(reAt!==this.arrivedAt){reAt=this.arrivedAt;reN=0;}reN++;early=false;
   let t=A.OPEN_RELEASE_SECONDS;while(t<A.OPEN_SECONDS&&A.openingAmount(t)<this.door)t+=.01;
   this.phase='opening';this.phaseTime=this.solo?t*1.02/A.OPEN_SECONDS:t;this.released=true;this.closedByPlayer=false;
   o.emit.call(this,'open');
  }
  if(pryable())startPry();
  lap();
  if(this.state==='playing')K=this.phase==='exit'||this.position<=1?0:Math.ceil(this.position-1e-6)+E;
 };
 P.update=function(dt){
  S=this;
  if(this.state==='playing')for(const k in T)T[k]=Math.max(0,T[k]-dt);
  paint();
  return o.update.call(this,this.state==='playing'&&T.fast>0?dt*1.7:dt);
 };
 let secs=0;
 const add=(k,s)=>{T[k]=Math.min(60,T[k]+(secs||s));return true;};
 const put=(...k)=>{if(mash)k=k.filter(x=>isHuman(x)||join(x));queue.push(...k.map(k=>({k,by})));queue.length=Math.min(queue.length,Math.max(100,EM*10));return true;};
 const FX={
  monster:()=>put('any'),
  horde:()=>put(...Array(Math.min(30,amount||3)).fill('any')),
  runner:()=>put('runner'),
  giant:()=>{if(mash)join('giant');else giants++;return true;},
  mimic:()=>put('mimic'),
  swap(){
   for(const f of [...S.route.keys()].filter(f=>f<S.floor).sort((a,b)=>b-a)){
    const list=S.route.get(f),i=list.findIndex(v=>v.kind==='human'&&!v.sideRoom);
    if(i<0)continue;
    const next=[...list],h=next[i];
    next[i]={kind:'mimic',anomaly:pick(C.PAINTED_MIMICS),look:Math.floor(Math.random()*2),delay:h.delay,duration:3.2,lane:h.lane,startDepth:h.startDepth};
    touch();S.route.set(f,next);return true;
   }
   return put('mimic');
  },
  jam:()=>add('jam',1.5),
  jamlong:()=>add('jam',3),
  slow:()=>add('slow',12),
  fast:()=>add('fast',12),
  snap:()=>{snap=Math.min(5,snap+1);return true;},
  reopen:()=>{reopen=Math.min(5,reopen+1);return true;},
  pry:()=>{if(pry.length<5)pry.push({n:amount,t:span,by});return true;},
  triple:()=>{triple=Math.min(5,triple+1);return true;},
  dark:()=>add('dark',6),
  flip:()=>add('flip',8),
  steal(){if(!S.rescued.length)return false;S.rescued.pop();return true;},
  more(){const k=more(amount||100);if(!k)return false;toast('＋'+k+'階！ 今 '+(Math.ceil(S.position)+E)+'階');return true;},
  up(){
   if(E>0)return more(5)>0;
   if(!['depart','travel'].includes(S.phase)){later.push('up');return true;}
   const n=Math.min(5,50-Math.ceil(S.position));if(n<1)return false;
   S.floor+=n;S.position+=n;S.visitors=[];S.encounterStarted=false;touch();return true;
  },
  restart(){K=0;S.reset(Date.now()>>>0,S.lastAmbushHall);S.start();return true;},
  clean(){S.visitors=S.visitors.filter(v=>v.kind==='human'||v.entered);const m=mash,at=S.arrivedAt,keep=stock;clearFx();stock=keep;pryAt=at;if(m){S.door=Math.min(S.door,.25);S.phaseTime=A.CLOSE_SECONDS*(1-Math.sqrt(S.door));}return true;},
  help(){const n=Math.min(100,amount||5)*cnt,w=by?by+'さん':'みんな';if(mash){assist(n);toast(w+'が '+n+'回 押してくれた！',true);}else{stock=Math.min(9999,stock+n);toast('次のこじ開けで '+w+'が '+n+'回 手伝う！',true);}return true;},
  barrier:()=>add('barrier',10),
  human:()=>S.rescued.length<15?put('human'):false,
 };
 const css=document.createElement('style');
 css.textContent='#bg-gauge{position:fixed;z-index:99999;pointer-events:none;right:16px;top:70px;min-width:300px;height:34px;background:#000b;border:2px solid #f0dfb8;border-radius:5px;overflow:hidden}#bg-gauge i{position:absolute;inset:0 auto 0 0;background:#c4242a;transition:width .3s}#bg-gauge span{position:relative;display:block;padding:0 14px;text-align:center;font:700 16px/30px "Yu Gothic UI","Meiryo",sans-serif;color:#fff;text-shadow:0 1px 2px #000;white-space:nowrap}#bg-mash{position:fixed;z-index:99999;pointer-events:none;left:50%;bottom:11%;translate:-50% 0;width:min(560px,80vw);padding:10px 18px 14px;background:#000d;border:3px solid #ffd84a;border-radius:8px;text-align:center;color:#fff;font:900 34px/1.3 "Yu Gothic UI","Meiryo",sans-serif}#bg-mash small{display:block;font-size:20px;color:#ffb3a8}#bg-mash b{color:#ffd84a;font-size:46px}#bg-mash div{height:12px;margin-top:6px;background:#444;border-radius:6px;overflow:hidden}#bg-mash i{display:block;height:100%;background:#e0332f}#bg-hud,#bg-msg{position:fixed;z-index:99999;pointer-events:none;font:700 18px "Yu Gothic UI","Meiryo",sans-serif;color:#fff;text-shadow:0 2px 0 #000,0 0 6px #000}#bg-hud{left:16px;top:66px;line-height:1.6;white-space:pre}#bg-who{position:fixed;z-index:99999;pointer-events:none;left:18px;bottom:calc(11% + 150px);display:flex;flex-direction:column;gap:10px;max-width:46vw}#bg-who>div{display:flex;align-items:center;gap:12px;width:fit-content;max-width:100%;padding:8px 20px 8px 12px;background:#000d;border:3px solid #ffd84a;border-radius:10px;color:#fff;font:700 20px/1.3 "Yu Gothic UI","Meiryo",sans-serif}#bg-who img{width:58px;height:58px;object-fit:contain}#bg-who div div{min-width:0}#bg-who b{display:block;color:#ffd84a;font-size:32px;font-weight:900;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}#bg-msg{left:0;right:0;top:15%;text-align:center}#bg-msg p{margin:0 auto 8px;width:fit-content;max-width:90%;padding:6px 18px;background:#a31217e6;font-size:24px;transition:opacity .4s}#bg-msg p.good{background:#1d6b57e6}';
 const hud=document.createElement('div'),msg=document.createElement('div');hud.id='bg-hud';msg.id='bg-msg';
 const bar=document.createElement('div'),fill=document.createElement('i'),cap=document.createElement('span');bar.id='bg-gauge';bar.append(fill,cap);bar.style.display='none';
 document.head.append(css);const mb=document.createElement('div'),mt=document.createElement('span'),mw=document.createElement('div'),mf=document.createElement('i');mb.id='bg-mash';mb.hidden=true;mw.append(mf);mb.append(mt,mw);
 document.body.append(hud,msg,bar,mb);
 let mashText='';
 function paintMash(){
  const m=live()?mash:null;if(mb.hidden!==!m)mb.hidden=!m;if(!m){mashText='';return;}
  const n=Math.max(0,m.need-m.hits),s=m.who+m.need+'/'+m.help+(m.grab?n:'が');
  if(s!==mashText){
   mashText=s;const w=document.createElement('small'),b=document.createElement('b');w.textContent=m.who+(m.grab?'　全部で'+m.need+'回'+(m.plus?'（ギフトで＋'+m.plus+'回）':'')+(m.help?'（手伝い '+m.help+'回）':''):'が');b.textContent=n;
   mt.replaceChildren(w,...(m.grab?['「閉」を連打！ あと',b,'回']:['こじ開けにくる！']));
  }
  mf.style.width=Math.max(0,1-m.t/m.limit)*100+'%';
 }
 // 結果の画面の「○階」も、増えた分を足した数にする
 const reached=document.getElementById('reached');
 if(reached&&window.MutationObserver)new MutationObserver(()=>{if(!E||!S||S.floor<=1)return;const a=reached.textContent,b=a.replace(new RegExp('(^|\\D)'+S.floor+'(?!\\d)'),'$1'+(S.floor+E));if(b!==a)reached.textContent=b;}).observe(reached,{childList:true,characterData:true,subtree:true});
 const canvas=document.getElementById('view');
 let last='';
 const names={fast:'倍速',slow:'扉ゆっくり',jam:'「閉」が押せない',dark:'停電',flip:'さかさま',barrier:'バリア'};
 // さかさまの間は、「閉」の押せる枠と文字も絵の場所へ動かす
 // Q・S・P・L でも「閉」を押せる。マウスで押したときと同じ道を通す。押しっぱなしは1回だけ
 document.addEventListener('keydown',e=>{
  if(e.repeat||e.ctrlKey||e.altKey||e.metaKey||!['KeyQ','KeyS','KeyP','KeyL'].includes(e.code)||S?.state!=='playing'||document.querySelector('dialog[open]')||e.target.closest?.('input,select,textarea'))return;
  e.preventDefault();document.getElementById('door-close').dispatchEvent(new PointerEvent('pointerdown',{button:0,cancelable:true}));
 });
 const door=document.getElementById('door-close'),word=document.getElementById('door-label');let turned=false,dx=0,dy=0;
 function turn(on){
  if(!door||!on&&!turned)return;
  if(!on){turned=false;dx=dy=0;door.style.translate='';if(word)word.style.display=word.style.rotate='';return;}
  const c=canvas.getBoundingClientRect(),b=door.getBoundingClientRect();if(!b.width)return;
  const x=2*(c.x+c.width/2-b.x-b.width/2+dx),y=2*(c.y+c.height/2-b.y-b.height/2+dy);
  if(turned&&Math.abs(x-dx)<1&&Math.abs(y-dy)<1)return;
  if(!turned&&word){word.style.display='inline-block';word.style.rotate='180deg';}
  turned=true;dx=x;dy=y;door.style.translate=x+'px '+y+'px';
 }
 function paint(){
  if(later.length&&live()&&['depart','travel'].includes(S.phase)){later.shift();FX.up();}
  const f=T.dark>0?'brightness(.09)':'',r=T.flip>0?'rotate(180deg)':'';
  if(canvas.style.filter!==f)canvas.style.filter=f;
  if(canvas.style.transform!==r)canvas.style.transform=r;
  turn(T.flip>0);
  const wait=queue.length+giants;
  const s='死亡 '+count.dead+'　生還 '+count.clear+'　合計救助 '+count.saved+'人'+(wait?'\n待っている化け物など '+wait:'')+(triple?'\n「閉」を3回押す（あと'+(3-(S&&pressAt===S.arrivedAt?presses:0))+'回）':'')+(pry.length?'\n扉のこじ開け あと'+pry.length+'回 来る':'')+(stock?'\n連打の手伝い '+stock+'回ぶん':'')+Object.keys(T).filter(k=>T[k]>0).map(k=>'\n'+names[k]+' '+Math.ceil(T[k])+'秒').join('');
  if(s!==last)hud.textContent=last=s;
  X?.labels(S);paintMash();
 }
 function toast(text,good){
  const p=document.createElement('p');p.textContent=text;if(good)p.className='good';
  msg.append(p);while(msg.children.length>3)msg.firstChild.remove();
  setTimeout(()=>{p.style.opacity=0;setTimeout(()=>p.remove(),400);},2600);
 }
 B.run=(id,text,good,sec,from,time,count)=>{
  // まとめ投げ：こじ開けの最中と「連打を手伝う」は全部数える。ふだんは1回に10個まで
  cnt=Math.min(mash||id==='help'?5000:10,Math.max(1,Math.floor(count)||1));
  by=String(from||'');
  secs=sec>0?Math.min(60,sec):0;amount=sec>0?Math.min(500,Math.max(1,Math.floor(sec))):0;span=time>0?Math.min(180,Math.max(1,time)):0;
  if(!live())return false;
  let ok;
  for(let i=id==='help'?1:cnt;i>0;i--){
  if(id==='charany')ok=put(X?.size()?'char:'+X.any():'any');
  else if(id.startsWith('char:'))ok=X?.has(id.slice(5))?put(id):false;
  else if(id.startsWith('m:'))ok=C.ENTITY_TYPES.includes(id.slice(2))&&put(id.slice(2));
  else ok=Object.hasOwn(FX,id)&&FX[id]();
  if(!ok)break;}
if(ok&&text)toast(String(text).slice(0,60),good);return ok;
 };
 // ギフトをくれた人の名札。同じ人の同じギフトは数を足す
 const cards=[],waits=[];
 const box=document.createElement('div');box.id='bg-who';document.body.append(box);
 function nextCard(){
  while(waits.length&&cards.length<2){
   const c=waits.shift(),e=document.createElement('div'),t=document.createElement('div'),n=document.createElement('b'),s=document.createElement('span');
   if(/^https:\/\//.test(c.img)){const i=new Image();i.referrerPolicy='no-referrer';i.onerror=()=>i.remove();i.src=c.img;e.append(i);}
   n.textContent=c.name+'さん';t.append(n,s);e.append(t);box.append(e);c.e=e;c.s=s;cards.push(c);drawCard(c);
  }
 }
 function drawCard(c){
  c.s.textContent=c.text+(c.n>1?' ×'+c.n:'');clearTimeout(c.timer);
  c.timer=setTimeout(()=>{c.e.remove();cards.splice(cards.indexOf(c),1);nextCard();},(waits.length>3?Math.min(1.5,c.sec):c.sec)*1000);
 }
 B.say=(name,text,n,img,sec)=>{
  name=String(name);text=String(text);n=Math.max(1,Math.floor(n)||1);
  const c=[...cards,...waits].find(c=>c.name===name&&c.text===text);
  if(c){c.n+=n;if(c.e)drawCard(c);return true;}
  if(waits.length<40)waits.push({name,text,n,img:String(img||''),sec:Math.max(1,Math.min(15,Number(sec)||4))});
  nextCard();return true;
 };
 let gauge='';
 B.setGauge=(on,n,max,label)=>{
  gauge=[on,n,max,label].join('|');bar.style.display=on?'':'none';
  fill.style.width=Math.min(100,n/max*100)+'%';cap.textContent='タップ '+n+' / '+max+'　'+label;
 };
 B.setPry=(on,base,rate,add,each)=>{PC={each:Object.fromEntries(Object.entries(each||{}).map(([k,n])=>[k,Math.min(100,Math.floor(n)||0)]).filter(x=>x[1]>0)),add:Math.max(0,Math.min(100,Math.floor(add)||0)),on:!!on,base:Math.max(1,Math.min(100,Math.floor(base)||10)),rate:Object.hasOwn(RATE,rate)?rate:'mid'};};
 B.setDoor=n=>{RM=Math.max(1,Math.min(10,Math.floor(n)||1));};
 B.setCrowd=n=>{EM=Math.max(1,Math.min(30,Math.floor(n)||3));};
 B.chance=chance;
 B.setChars=(list,r)=>{
  if(!X)return;
  rev=r;X.set(list).then(()=>{B.charError='';}).catch(()=>{B.charError='絵を読めませんでした';});
 };
 // ギフト表の絵：タイトル画面のあいだに作る
 const Q=await window.__bgShots(base).catch(()=>null);
 B.pics={};let picsRev='',picsAt='';
 const shoot=()=>{
  if(!Q?.ready())return;
  const key=VERSION+'-'+rev+'-p3';if(key===picsAt)return;picsAt=key;
  const out={...B.pics};for(const k in out)if(k.startsWith('char:'))delete out[k];
  for(const id of Q.ids)if(!out[id])try{out[id]=Q.take(id);}catch{}
  if(X)for(const id of X.ids())try{out['char:'+id]=Q.char(X.visitor(id,0));}catch{}
  B.pics=out;picsRev=key;
 };
 setInterval(shoot,700);
 B.setCount=c=>{Object.assign(count,c);paint();};
 B.state=()=>({ready:true,error:'',picsRev,charError:B.charError||'',chars:X?.size()??0,rev,version:VERSION,playing:!!live(),state:S?.state,phase:S?.phase,floor:S?.floor,rescued:S?.rescued.length??0,gauge,triple,pry:pry.length,extra:E,stock,reopen,reN:S&&reAt===S.arrivedAt?reN:0,doorCfg:RM,crowdCfg:EM,keepSet:kset,keepOn:KO,keepFloor:kept(),soundCfg:Math.round(VO.bgm*100)+'|'+Math.round(VO.se*100),pryCfg:[PC.on,PC.base,PC.rate,PC.add,eachKey(PC.each)].join('|'),mash:mash&&{who:mash.who,need:mash.need,plus:mash.plus,help:mash.help,hits:mash.hits,grab:mash.grab,t:mash.t,limit:mash.limit},queue:queue.length+giants,visitors:S?.visitors.map(v=>v.kind+(v.archetype?':'+v.archetype:'')),door:S?.door,...count,fx:{...T}});
 B.ready=true;
})().catch(e=>{B.error=String(e.message||e);});
})();
