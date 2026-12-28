// 追加キャラを、ゲームの中の人や化け物として立たせる
window.__bgChars=async(base,getSim)=>{
 const [{Lift3D:R},{shell,drawing},{personHeight},{motionTrack},A]=await Promise.all(['render-3d.js','body-3d.js','mimic-3d.js','entity-motion.js','atmosphere.js'].map(f=>import(base+f)));
 for(const k of ['movingSuit','costume','prepare'])if(typeof R.prototype[k]!=='function')throw Error(k);
 const chars=new Map(),byLook=new Map(),cache=new WeakMap();let n=0;
 const o={moving:R.prototype.movingSuit,costume:R.prototype.costume,prepare:R.prototype.prepare};
 const load=src=>new Promise((ok,no)=>{const i=new Image();i.onload=()=>ok(i);i.onerror=no;i.src=src;});
 function skin(img){
  const c=drawing(256,320),k=Math.min(246/img.width,306/img.height),w=img.width*k,h=img.height*k;
  c.imageSmoothingQuality='high';c.filter='saturate(.78) brightness(.86) contrast(1.04)';
  c.drawImage(img,128-w/2,313-h,w,h);
  return {canvas:c.canvas,box:{left:0,top:0,width:256,height:320,scale:h,cx:128,head:313-h}};
 }
 function mesh(st,c,key){
  const s=c.skins[key]||c.skins.stand;
  let m=cache.get(st);if(!m)cache.set(st,m=new Map());
  if(!m.has(s))m.set(s,st.dress(shell(drawing(100,128),100,128,s.box,null,s.canvas)));
  return m.get(s);
 }
 R.prototype.prepare=function(s){
  for(const v of s.visitors)if(v.archetype?.char&&!this.motions.has(v.archetype))this.motions.set(v.archetype,{sheet:null});
  return o.prepare.call(this,s);
 };
 R.prototype.movingSuit=function(a,i){
  const c=a.pose?.id?.char;if(!c)return o.moving.call(this,a,i);
  const p=a.pose.phase,h=c.h;a.height=h;
  if(p>=8){
   const t=(p-8)/4,f=motionTrack([[0,0],[.3,.1],[1,1]],t);
   a.base[1]+=f*(1.70*1.38*.764-h*.84);
   return mesh(this.stage,c,t>.12&&c.skins.attack?'attack':'stand');
  }
  a.base[1]+=Math.abs(Math.sin(p*Math.PI/4))*.045;a.base[0]+=Math.sin(p*Math.PI/4)*.035;
  if(c.role==='fake'&&a.base[2]>2.75)return mesh(this.stage,c,'stand');
  if(c.role==='fake'&&c.skins.attack)return mesh(this.stage,c,'attack');
  return mesh(this.stage,c,c.skins.walk1?(p%8<4?'walk1':c.skins.walk2?'walk2':'stand'):'stand');
 };
 R.prototype.costume=function(key){
  const m=/^(?:human|escape)-(0\.\d+)$/.exec(key),c=m&&byLook.get(m[1]);
  if(m&&!c)return o.costume.call(this,'human-0');
  if(!c)return o.costume.call(this,key);
  return mesh(this.stage,c,c.skins.walk1?(Math.floor(getSim().clock*3.4)%2?'walk1':c.skins.walk2?'walk2':'stand'):'stand');
 };
 const layer=document.createElement('div');layer.style.cssText='position:fixed;inset:0;pointer-events:none;z-index:99998;overflow:hidden';document.body.append(layer);
 const tags=new Map();
 return {
  size:()=>chars.size,
  has:id=>chars.has(id),
  ids:()=>[...chars.keys()],
  any:()=>{const k=[...chars.keys()];return k[Math.floor(Math.random()*k.length)];},
  info:id=>chars.get(id),
  async set(list){
   const keep=new Set();
   for(const d of list){
    const skins={};
    for(const k of ['stand','walk1','walk2','attack'])if(d.imgs?.[k])skins[k]=skin(await load(d.imgs[k]));
    if(!skins.stand)continue;
    const old=chars.get(d.id),c=old||{type:Object.assign(new String('hasshaku')),look:(++n)/1000};
    Object.assign(c,{id:d.id,name:String(d.name||'').slice(0,20),role:d.role,tag:d.tag!==false,h:Math.max(.8,Math.min(2.6,Number(d.h)||1.7)),skins});
    c.type.char=c;personHeight[c.look]=c.h;byLook.set(String(c.look),c);chars.set(d.id,c);keep.add(d.id);
   }
   for(const id of [...chars.keys()])if(!keep.has(id))chars.delete(id);
  },
  visitor(id,t){
   const c=chars.get(id);if(!c)return null;
   const lane=[-.4,0,.4][Math.floor(Math.random()*3)];
   if(c.role==='human')return {kind:'human',look:c.look,char:c,rushed:true,delay:t+.1,duration:2.7,startDepth:5.2,lane:lane*.7};
   if(c.role==='fake')return {kind:'entity',archetype:c.type,char:c,look:0,startDepth:4.8,delay:t+.1,duration:3.3,lane,cycles:3};
   return {kind:'entity',archetype:c.type,char:c,look:0,pursuing:true,startDepth:13,delay:t+.2,duration:3.2,lane,cycles:6};
  },
  // 足音（元の化け物と同じ合図を出す）
  steps(S,emit){
   if(!S.encounterStarted)return;
   for(const v of S.visitors)if(v.char&&v.kind==='entity'&&!v.rejected){
    const b=Math.floor(v.progress*v.cycles*2);
    if(b>(v.beat||0)){v.beat=b;emit('step',{runner:!!v.pursuing,distance:1-v.progress,weight:1,foot:b%2,side:Math.sign(v.lane)});}
   }
  },
  labels(S){
   const view=document.getElementById('view').getBoundingClientRect(),seen=new Set(),put=[];
   if(S.state==='playing'&&S.encounterStarted&&S.door>.5)for(const v of S.visitors){
    const text=[v.char?.tag&&v.char.name,v.by&&v.by+'さん'].filter(Boolean).join('／');
    if(!text||v.entered||v.blocked||v.progress<=0)continue;
    const p=A.visitorPose(v,S.openTime),e=tags.get(v.id)||document.createElement('span');
    if(!tags.has(v.id)){e.textContent=text;e.style.cssText='position:absolute;transform:translate(-50%,-100%);font:900 26px/1.35 "Yu Gothic UI","Meiryo",sans-serif;color:'+(v.by?'#ffd84a':'#fff')+';background:#000c;padding:1px 12px;border-radius:6px;white-space:nowrap';layer.append(e);tags.set(v.id,e);}
    put.push({e,x:view.left+p.x*view.width,w:e.offsetWidth,near:p.foot,y:Math.max(view.top+44,view.top+(p.foot-p.height*(v.char?v.char.h/1.7:1)*1.02)*view.height)});
    seen.add(v.id);
   }
   // 近い人から置き、名前が重なるときは上へずらす
   const done=[];
   for(const a of put.sort((a,b)=>b.near-a.near)){
    for(let i=0;i<8;i++){const b=done.find(b=>Math.abs(a.x-b.x)<(a.w+b.w)/2+4&&Math.abs(a.y-b.y)<40);if(!b)break;a.y=b.y-40;}
    done.push(a);a.e.style.left=a.x+'px';a.e.style.top=a.y+'px';a.e.style.visibility=a.y<view.top+38?'hidden':'';
   }
   for(const [id,e] of tags)if(!seen.has(id)){e.remove();tags.delete(id);}
  }
 };
};
