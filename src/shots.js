// ギフト表の絵を、その場でゲームの場面から作る（絵のファイルは持ち歩かない）
window.__bgShots=async base=>{
 const [{Lift3D:R},{LiftSimulation:L},A,{drawPanel}]=await Promise.all(['render-3d.js','simulation.js','atmosphere.js','render-v2.js'].map(f=>import(base+f)));
 let view=null,real=null,own=false;const draw=R.prototype.draw;
 // 階が増えている間は、表示盤に増えた分を足した数を出す
 let shown=null;const small=document.getElementById('portrait-floor');
 const board=(v,s)=>{
  const e=own?0:window.__bougai?.extra?.()||0;
  if(!e||!v.panel||!v.cabinPlate||!v.panelTexture){if(shown!==null){shown=null;v.panelFloor=null;}return;}
  const n=Math.ceil(s.position)+e;v.panelFloor=Math.ceil(s.position);if(small)small.textContent=n;
  if(n===shown)return;shown=n;
  const c=v.panel.getContext('2d'),gl=v.gl;c.drawImage(v.cabinPlate,0,0);drawPanel(c,{...s,phase:'open',floor:n,position:n});
  gl.bindTexture(gl.TEXTURE_2D,v.panelTexture);gl.texSubImage2D(gl.TEXTURE_2D,0,0,0,gl.RGBA,gl.UNSIGNED_BYTE,v.panel);
 };
 R.prototype.draw=function(s){if(!own){view=this;real=s;}board(this,s);return draw.call(this,s);};
 const W=640,H=360,ew=480,eh=300;
 const ent=(archetype,x={})=>({kind:'entity',archetype,look:0,pursuing:true,startDepth:13,delay:1,duration:3.2,lane:0,...x});
 const man=(look,x={})=>({kind:'human',look,delay:1,duration:2.7,startDepth:4.8,lane:0,...x});
 const fake=(anomaly,x={})=>({kind:'mimic',anomaly,look:1,delay:1,duration:3.2,startDepth:4.8,lane:0,...x});
 const giant={kind:'boilerman',look:0,lane:-.3,startDepth:6.45,delay:2,duration:1.5,solo:true};
 const run={kind:'runner',look:6,pursuing:true,delay:1,duration:2.6,lane:0};
 const grab=(list,{door=1,floor=48}={})=>{
  const s=new L(7);s.state='playing';s.phase='open';s.door=door;s.floor=s.position=floor;s.clock=50;s.encounterStarted=true;s.route=new Map([[floor,[]]]);s.openTime=4;
  s.visitors=list.map(([v,p],i)=>{const q={...v,id:'s'+i,progress:p,entered:false,rejected:false};q.delay=s.openTime-q.duration*p;q.gaitPhase=A.gaitPhase(q,s.openTime);return q;});
  own=true;let c;const aim=view.target;
  try{
   view.eye=[0,0,0];view.target=[0,0];
   for(let i=0;i<14;i++){s.clock+=.1;view.draw(s);}
   c=document.createElement('canvas');c.width=W;c.height=H;c.getContext('2d',{willReadFrequently:true}).drawImage(view.canvas,0,0,W,H);
  }finally{view.target=aim;view.route=null;if(real)view.draw(real);own=false;}
  return c;
 };
 let blank=null;
 // 誰もいない廊下と比べて、体と顔の場所を見つける
 const find=c=>{
  blank??=grab([]).getContext('2d').getImageData(0,0,W,H).data;
  const d=c.getContext('2d').getImageData(0,0,W,H).data,rows=[];
  for(let y=0;y<H;y++){let n=0,sx=0;for(let x=125;x<425;x++){const i=4*(y*W+x);if(Math.abs(d[i]-blank[i])+Math.abs(d[i+1]-blank[i+1])+Math.abs(d[i+2]-blank[i+2])>42){n++;sx+=x;}}rows.push([n,sx]);}
  let top=0;while(top<H-4&&!(rows[top][0]>5&&rows[top+1][0]>5&&rows[top+2][0]>5&&rows[top+3][0]>5))top++;
  let n=0,sx=0;for(let y=top;y<Math.min(H,top+34);y++){n+=rows[y][0];sx+=rows[y][1];}
  return top<H-4?[sx/n,top]:[275,90];
 };
 const frame=(src,left,top,w,fx)=>{
  const h=w*eh/ew,o=document.createElement('canvas');o.width=ew;o.height=eh;const g=o.getContext('2d');
  const x=Math.max(0,Math.min(W-w,left)),y=Math.max(0,Math.min(H-h,top));
  g.imageSmoothingQuality='high';g.filter='brightness(1.6) contrast(1.1) saturate(1.2)';g.drawImage(src,x,y,w,h,0,0,ew,eh);g.filter='none';
  fx?.(g,o);
  const d=g.createRadialGradient(ew*.36,eh*.4,90,ew*.45,eh*.5,ew*.72);d.addColorStop(0,'#0000');d.addColorStop(1,'#000a');g.fillStyle=d;g.fillRect(0,0,ew,eh);
  return o.toDataURL('image/jpeg',.88);
 };
 // 顔を左よりに置く（右にはギフトの絵がのる）。gap は頭の上のあき
 const close=(v,p,w,fx,gap=.07)=>{const c=grab([[v,p]]),[x,y]=find(c);return frame(c,x-w*.34,y-w*gap,w,fx);};
 const text=(g,t,x,y,size,color='#fff')=>{g.font='900 '+size+'px "Yu Gothic UI","Meiryo","Noto Sans CJK JP",sans-serif';g.textAlign='center';g.textBaseline='middle';g.lineJoin='round';g.lineWidth=size*.2;g.strokeStyle='#000';g.strokeText(t,x,y);g.fillStyle=color;g.fillText(t,x,y);};
 const glow=(g,color,x=ew*.36,y=eh*.45,r=230)=>{g.globalCompositeOperation='screen';const d=g.createRadialGradient(x,y,0,x,y,r);d.addColorStop(0,color);d.addColorStop(1,'#000');g.fillStyle=d;g.fillRect(0,0,ew,eh);g.globalCompositeOperation='source-over';};
 const zoom=(g,o,n,step,a)=>{const t=document.createElement('canvas');t.width=ew;t.height=eh;t.getContext('2d').drawImage(o,0,0);g.globalAlpha=a;for(let i=1;i<=n;i++){const k=1+i*step;g.drawImage(t,ew*.36*(1-k),eh*.4*(1-k),ew*k,eh*k);}g.globalCompositeOperation='lighten';g.globalAlpha=.75;g.drawImage(t,0,0);g.globalAlpha=1;g.globalCompositeOperation='source-over';};
 const button=fx=>frame(grab([]),441,206,92,(g,o)=>{text(g,'閉',ew*.355,eh*.46,84,'#f2dfb4');fx(g,o);});
 const cross=g=>{g.lineCap='round';for(const [w,c] of [[38,'#000'],[24,'#ff2a2a']]){g.lineWidth=w;g.strokeStyle=c;g.beginPath();g.moveTo(85,50);g.lineTo(258,225);g.moveTo(258,50);g.lineTo(85,225);g.stroke();}};
 const lift=fx=>frame(grab([],{floor:50}),428,40,120,fx);
 const M={hasshaku:[.93,185],zombie:[.95,120],'red-woman':[.95,130],anomaly:[.94,140],'sack-head':[.95,130],'split-face':[.95,125],'mirror-face':[.94,130],'many-eyes':[.95,130],'long-arms':[.93,185],'back-bent':[.93,190],'moth-host':[.92,170],crawler:[.93,190]};
 const mon=(a,fx,k=1)=>close(ent(a),M[a][0],M[a][1]*k,fx);
 const T={
  monster:()=>mon('zombie'),
  horde:()=>frame(grab([[ent('hasshaku'),.76],[ent('zombie',{lane:-.62}),.9],[ent('sack-head',{lane:.5}),.88]]),180,72,230),
  runner:()=>close(run,.95,140,(g,o)=>zoom(g,o,7,.035,.2)),
  giant:()=>close(giant,.74,200,null,.05),
  mimic:()=>close(fake('neck'),.84,150),
  swap:()=>close(fake('mouth',{look:0}),.86,125),
  jam:()=>button(cross),
  jamlong:()=>button(g=>{glow(g,'#a00000');cross(g);}),
  triple:()=>button(g=>text(g,'×3',ew*.36,eh*.16,84,'#ffd84a')),
  slow:()=>frame(grab([[ent('red-woman'),.93]],{door:.55}),150,35,300),
  reopen:()=>frame(grab([[ent('long-arms'),.93]],{door:.75}),165,60,280),
  pry:()=>frame(grab([[ent('long-arms'),.95]],{door:.3}),190,70,200,g=>text(g,'連打',ew*.36,eh*.84,64,'#ffd84a')),
  snap:()=>frame(grab([[man(5),.9]],{door:.22}),185,75,210),
  fast:()=>frame(grab([[ent('split-face'),.9]]),180,60,230,(g,o)=>zoom(g,o,9,.06,.2)),
  dark:()=>mon('red-woman',g=>{const d=g.createRadialGradient(ew*.36,eh*.36,30,ew*.36,eh*.36,230);d.addColorStop(0,'#0000');d.addColorStop(1,'#000e');g.fillStyle=d;g.fillRect(0,0,ew,eh);},1.2),
  flip:()=>{const c=grab([[ent('anomaly'),.92]]),[x,y]=find(c),r=document.createElement('canvas');r.width=W;r.height=H;const g=r.getContext('2d');g.translate(W,H);g.rotate(Math.PI);g.drawImage(c,0,0);const w=200,h=w*eh/ew;return frame(r,W-x-w*.36,H-y-h*.78,w);},
  steal:()=>{const a=grab([[man(1),.9]]),b=grab([]),[x,y]=find(a),m=document.createElement('canvas');m.width=W;m.height=H;const g=m.getContext('2d');g.drawImage(b,0,0);g.globalAlpha=.5;g.filter='hue-rotate(150deg) brightness(1.7)';g.drawImage(a,0,0);return frame(m,x-46,y-12,135);},
  up:()=>lift(g=>text(g,'▲',ew*.36,eh*.2,90,'#ff4a3d')),
  more:()=>lift(g=>{glow(g,'#7a1200',ew*.36,eh*.5,240);text(g,'▲▲▲',ew*.36,eh*.2,72,'#ff4a3d');}),
  restart:()=>lift(g=>{glow(g,'#a00000',ew*.36,eh*.5,260);}),
  human:()=>close(man(1),.9,135,g=>glow(g,'#5a4316')),
  barrier:()=>close(man(5),.88,150,g=>{glow(g,'#0a4a8a',ew*.36,eh*.5,280);g.strokeStyle='#a8ecff';g.lineWidth=3;g.globalAlpha=.4;for(let y=0;y<8;y++)for(let x=0;x<11;x++){const a=x*48+(y%2)*24,b=y*42;g.beginPath();for(let i=0;i<6;i++){const t=Math.PI/3*i+Math.PI/6;g.lineTo(a+27*Math.cos(t),b+27*Math.sin(t));}g.closePath();g.stroke();}g.globalAlpha=1;}),
  help:()=>button(g=>{glow(g,'#0a6a3a');text(g,'連打',ew*.36,eh*.16,72,'#8dffb8');}),
  clean:()=>frame(grab([]),160,20,290,g=>glow(g,'#f0e0a8',ew*.4,eh*.45,250)),
  charany:()=>frame(grab([[man(3),.72],[man(9,{lane:-.45}),.87],[man(7,{lane:.42}),.88]]),175,85,230)
 };
 for(const a in M)T['m:'+a]=()=>mon(a);
 return {
  ready:()=>!!view?.ready&&real?.state==='title'&&document.getElementById('loading')?.hidden!==false,
  ids:Object.keys(T),take:id=>T[id](),char:v=>close({...v,lane:0},.9,180)
 };
};
