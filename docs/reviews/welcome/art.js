// Original pixel illustrations for the Welcome proposal. Every layer uses the
// same low resolution grid, including the horizon and its reflection.
function illustrate(canvas, name) {
  const g = canvas.getContext('2d'), w = canvas.width, h = canvas.height;
  let seed = 156;
  const rand = () => (seed = seed * 16807 % 2147483647) / 2147483647;
  const int = n => Math.floor(rand() * n);
  const box = (x,y,a,b,c) => {
    g.fillStyle = c;
    g.fillRect(Math.round(x),Math.round(y),Math.round(a),Math.round(b));
  };
  const line = (x,y,x2,y2,c) => {
    const n = Math.max(Math.abs(x2-x),Math.abs(y2-y),1);
    for (let i=0;i<=n;i++) box(x+(x2-x)*i/n,y+(y2-y)*i/n,1,1,c);
  };
  const grad = (x,y,u,v,colors) => {
    const a = g.createLinearGradient(x,y,u,v);
    colors.forEach((c,i) => a.addColorStop(i/(colors.length-1),c));
    return a;
  };
  const disk = (x,y,r,c,skip=()=>false) => {
    for(let i=-r;i<=r;i++) {
      const a = Math.floor(Math.sqrt(r*r-i*i));
      if (!skip(i)) box(x-a,y+i,2*a+1,1,c);
    }
  };
  function glow(x,y,r,c) {
    const a=g.createRadialGradient(x,y,0,x,y,r);
    a.addColorStop(0,c); a.addColorStop(1,c.slice(0,7)+'00');
    box(x-r,y-r,2*r,2*r,a);
  }
  function stars(count,height) {
    for(let i=0;i<count;i++) {
      const x=int(w),y=int(height);
      box(x,y,1,1,['#83cfff','#b7a6f5','#ffffff77','#ffe5b9','#adbdff77'][int(5)]);
      if(i%15===0) {
        box(x-1,y,3,1,'#b3e3ff');
        box(x,y-1,1,3,'#edfbff');
        glow(x,y,5,'#509fff77');
      }
    }
  }
  function skyline() {
    const x0=375, y0=51, water=82;
    box(0,0,w,h,grad(0,0,0,water,['#12193b','#252664','#6142a4','#c366b4','#ff9685']));
    glow(x0,y0,104,'#ff7297');
    glow(x0,y0,56,'#ff9653');
    stars(135,53);
    disk(x0,y0,28,grad(0,23,0,76,['#fff3bd','#ffbe84','#ff7359','#ef4374']),i=>i>0 && i%5===0);
    for(let i=0;i<36;i++) {
      const x=int(w),y=28+int(42),wide=4+int(38);
      if(Math.abs(x-x0)<27 && y<52) continue;
      box(x,y,wide,1,'#ffaea67a');
      box(x+wide/4,y-1,wide/2,1,'#ffafa853');
      if(i%4===0) box(x-3,y+2,wide,1,'#ffe7b074');
    }
    for(const [x,y,len] of [[257,27,24],[318,11,13],[460,18,16]]) {
      for(let i=0;i<len;i++) box(x+i,y-i*.42,1,1,'rgba(168,220,255,'+(1-i/len)+')');
      box(x,y,2,1,'#fff');
    }
    // Silhouettes behind the skyline.
    for(let layer=0;layer<2;layer++) {
      for(let x=0;x<w;x++) {
        const y=54+layer*10+7*Math.sin(x*.053+layer)+4*Math.cos(x*.16)+2*Math.cos(x*.39)+int(2);
        const top=Math.floor(y+Math.max(0,16-Math.abs(x-x0)/3));
        box(x,top,1,water-top,layer?'#60367f':'#9f4c92');
      }
    }
    function tower(x,y,b,palette) {
      const [a,v,s,t]=palette;
      const right=x<x0;
      box(x,y,b,water-y,a);
      box(right?x+b-3:x,y,3,water-y,v);
      box(x,y,b,1,t);
      if (b>5) {
        box(x+2,y-2,b-4,2,a);
        if(rand()>.3) {
          const k=3+int(12);
          box(x+3,y-k,1,k,a); box(x+3,y-k,1,1,'#ffc5b2');
        }
      }
      for(let r=y+2;r<water-1;r+=2) for(let j=x+1;j<x+b-1;j+=2) {
        if(rand()>.59) box(j,r,rand()>.88?2:1,1,rand()>.63?t:s);
      }
      if(rand()>.54) box(right?x+b-1:x,y+1,1,2+int(9),t);
    }
    const distant=['#442f78','#854485','#a25ca2','#ffaeac'];
    const middle=['#202054','#46377c','#6a61bf','#ff896f'];
    const near=['#141738','#253275','#3e74be','#71e5fe'];
    for(let layer=0;layer<3;layer++) {
      for(let x=160;x<w;) {
        const b=3+int(6+layer*3);
        const height=2+int(8)+Math.abs(x-x0)*.23+int(16)-layer*6;
        tower(x,Math.floor(water-Math.max(3,Math.min(58,height))),b,[distant,middle,near][layer]);
        x+=b+int(2);
      }
    }
    // The pair of lit towers and the communications mast.
    tower(427,34,16,middle);
    tower(431,26,8,middle);
    box(436,15,1,18,'#322451'); box(436,15,1,1,'#ffdb9e');
    box(428,35,1,24,'#ff9281'); box(441,37,1,13,'#8aa6ff');
    tower(295,41,13,near); tower(321,54,8,middle);
    tower(404,57,9,near); tower(415,47,11,near);
    tower(456,29,13,near); tower(462,39,18,near);
    box(464,43,3,13,'#c34999');box(464,49,3,1,'#ff9a99');
    for(let x=0;x<w;x++) {
      const y=water-2-int(4);
      box(x,y,1,water-y,'#101735');
      if(rand()<.25) box(x,water-2,2,1,rand()<.5?'#ffba8e':'#52c8fd');
    }
    box(0,water,w,h-water,grad(0,water,0,h,['#57387f','#2a2861','#151d3a','#101521']));
    glow(x0,85,43,'#ff527384');
    for(let i=0;i<1100;i++) {
      const x=180+int(w-180),y=water+int(h-water);
      const d=Math.abs(x-x0);
      const c=d<25+int(17)?['#ff958e','#ffe4b7','#fc6292']:['#529af1','#44d9ff','#bf6be8','#ff8998'];
      box(x,y,1+int(5),1,c[int(c.length)]+(y<89?'b0':'63'));
    }
    // Near shore. Steps and antenna clusters frame the lit water.
    for(let i=0;i<145;i++) {
      const x=int(w),edge=Math.min(100+(x-335)*.19+3*Math.sin(x*.08),100-(x-438)*.27);
      if(edge<107) box(x,edge+int(7),4+int(24),22,'#101521');
    }
    for(const x of [240,275,494,507]) {
      const y=x>480?58:72;
      box(x,y,3,43,'#101521');box(x-3,y+3,9,1,'#101521');box(x+1,y-6,1,6,'#101521');
    }
    for(let x=0;x<w;x++) {
      let a=Math.min(1,Math.max(0,(x-199)/110));
      a=a*a*(3-2*a);
      box(x,0,1,h,'rgba(14,20,36,'+(.98*(1-a))+')');
    }
    for(let i=0;i<56;i++) {
      let x=int(250),y=int(93);
      if(y<25||y>74||x>214||x<26) box(x,y,1,1,i%3?'#526498':'#95aff5');
    }
    box(0,88,w,24,grad(0,88,0,112,['#10152100','#10152166','#101521']));
  }
  // Each character is one pixel. Dots are transparent.
  function sprite(rows,x,y,palette,scale=1) {
    rows.forEach((row,j)=>[...row].forEach((ch,i)=>{
      if(palette[ch]) box(x+i*scale,y+j*scale,scale,scale,palette[ch]);
    }));
  }
  function suns() {
    box(0,0,w,h,grad(0,0,0,h,['#201839','#432052','#e44542','#ff8051']));
    stars(82,37);
    glow(153,29,33,'#ff3525');
    glow(179,17,21,'#ff5c53');
    disk(150,30,18,grad(0,12,0,47,['#ffe38f','#ff9e46','#ff5348']));
    disk(168,12,8,grad(0,4,0,20,['#ffcc8c','#ff6058']));
    for(let i=0;i<20;i++) box(125+int(100),27+int(16),4+int(16),1,'#ff645595');
    for(let j=0;j<3;j++) {
      for(let i=80;i<w;i++) {
        let y=42+Math.sin(i*.14+j*2)*4+Math.cos(i*.33)*2+int(3)+j*7;
        box(i,y,1,h, ['#af334e','#672143','#371c39'][j]);
        if(j>0 && int(3)===0) box(i,y,2,1,j===1?'#ed6559':'#b03347');
      }
    }
    for(let i=0;i<90;i++) box(120+int(106),53+int(26),1+int(6),1,int(2)?'#a33748':'#ed5537');
    for(let i=0;i<90;i++) {
      let x=150+int(80),y=64+int(9)+(x<179?(179-x)*.5:0);
      box(x,y,3+int(8),20,'#1e142a');box(x,y,3,1,'#662843');
    }
    box(0,0,161,h,grad(78,0,161,0,['#231c37','#231c37eb','#231c377c','#231c3700']));
    // A backlit explorer looking towards the twin suns.
    sprite([
      '.......kkkkkkkkk......',
      '.....kkwwwwwwwwwkk....',
      '....kwwwwwwwwwwwbbk...',
      '...kwwwwllllllwwbbbk..',
      '..kwllllkkkkkkllwbbk..',
      '..klkkkkoooorrkkllbbk.',
      '.klkwwwyyooorrmkkllbk.',
      '.kwkwwyyooorrmmmkklbk.',
      '.kwkyyyooorrmmmmkkbbk.',
      '.kwkyyooorrrmmmmkkbbk.',
      '.klkoorrrmmmmmmkkllbk.',
      '..kwkkkkkkkkkkkkllbk..',
      '..kwwwllllllllllbbbk..',
      '...kkwwwrrrrrwwbbkk...',
      '.....kkllllllkkbkkkkk.',
      '....kwwkkkkkkbbbbkwwk.',
      '...kwlwwwwwwbllbbkllkk',
      '...kwlwwrrwwklwbbkllbk',
      '..kwblwwwlwbkwwwbklbbk',
      '..krlkbbllbbkrrrbklbbk',
      '..krlkwkekwlkwwbbkbbbk',
      '.kwbkkwbkkblkwwbbkbbbk',
      '.kbbkwwwwwwwkbbkkkkkk.',
      '..kkklbbbbbbkkkbbk....',
      '....kwwlkkklwwwbbk....',
      '....kwlbk.klwwbbbk....',
      '...kwllbk.klwwbbbk....',
      '...krrrbk..krrrbbk....',
      '..kwwllbk..kwllbbk....',
      '..kkkkkkk..kkkkkkk....'
    ],175,9,{k:'#16132a',w:'#fff4d5',l:'#b2c7ec',b:'#5973b0',o:'#ff9933',r:'#f24836',m:'#862644',y:'#ffdd60',e:'#74ebff'},2);
    for(let i=0;i<18;i++) {
      const x=120+int(46),y=51+int(23);
      box(x,y,1,1,'#ffb356');
    }
  }
  const palette={w:'#fff4e0',k:'#091629',y:'#ffe17a',a:'#ffac3f',o:'#ec602a',r:'#ef3953',p:'#ff93b1',
    g:'#5ad950',m:'#d4f465',v:'#219368',t:'#135c64',b:'#168dbb',c:'#52eeff',l:'#b2a0ff',u:'#785cf5',s:'#4732ac',d:'#6d3750'};
  const icons={
    tiles:['...............','..mgg....mg....','..gg..gm.gg.m..','.mgmgmgmmggmgm.','mggmmggggmgggmg','ggggvggggvggggg','vgvvvggvggvvvvg','ovoaovvagvavvov','aodooovooooadov','oooadodaooooood','doodooooodadood','odoaodoodooddod','odddooddooodddd','ddddddddddddddd'],
    sprite:['...gg..........','..gmg.....mm...','.vmgg..gmmg....','.tvgggggg......','..tggmmmmmgg...','.vgmmgmggggvg..','.vggggggkgkg...','gvgvgwggkgkg...','gvtvgwwwywwwggg','vgvgtwyyyywgtgg','.ttvvgwwwggttv.','...tvggvggvt...','...ttttgttt....','..aaottt.aaao..','.ayao....oaaa..'],
    sound:['.............uu','..........uuull','.......uuulllll','....uuulllllllu','....ullllluuulu','....ullluu...lu','....ulu......lu','....ulu......lu','....ulu...uulll','....ulu..ulwwwl','..uulll..ullllu','.ulwwwl..sllluu','.ullllu...suuu.','.sllluu........','..suuu.........'],
    ship:['.......w.......','......wck......','......wwb......','.....wwwwb.....','.....wrprb.....','....wwrrrwb....','...wccwwwwb....','...bklccckl....','..rkkbccbkkp...','..pwwkbbkwwr...','.prrrkwwkrrrp..','rp.kk.oo.kk.rr.','r.....ay......r','......yy.......','.......w.......'],
    leaf:['......vmm......','.....vmgg......','..mmmvgvvggmm..','.mggmgggggggmg.','.vgvvgggmgggvv.','..vvmmggmgggv..','...vgggvvvvv...','....vgtattv....','.....toat......','......oat......','......oot......','.....aooat.....','...mmvgvtgg....','.mgvgvgvgvggm..','vvvvvtvvvvtvvvg'],
    gem:['...............','...cccccwwcc...','..cwwwwccbcbc..','.cwcwccccbbcbc.','cwwcwwwcccbbbbb','ccwcccccccbbbbb','bcwccbcbbccbbbu','.bcccbccbccbbu.','..bbbcbbbcbbu..','...bbccbbcbu...','....bbccbbb....','.....bccbb.....','......bcb......','.......b.......'],
    crown:['...............','.......y.......','y.....yya.....y','ya....yyy....ay','ywa..yyyya..awy','aywyaayyyaaywya','.ayyyyyyyyyyya.','.oyyyayayyyyao.','.ayyyaaaayaaao.','..aaaarpraaaa..','..yyaarrraayy..','..oaoaaaaaoao..','..yyyyyyyyyyy..','..aaaaaaaaaaa..'],
    rocket:['.........www...','.......wwwww...','......wwccww...','.....wwckbww...','....wwwwwwwb...','...rwwwwwwwb...','.rrrwwwwwwbr...','rrrwwwwwbbrr...','..kwwwwb.rrr...','..aakbb..rr....','.ayyok...r.....','oyya...........','oya............','oa.............'],
    empty:['...............','...cccccccc....','..ccbbbbbbbc...','..cb.....bbc...','..cb.ccc.bbc...','..cb.....bbc...','..cb.ccc.bbc...','..cbbbbbbbbc...','..cccccccccc...','..cbbccccbbc...','..cbbccbcbbc...','..cbbccccbbc...','..cccccccccc...']
  };
  if(name==='sky') skyline();
  else if(name==='suns') suns();
  else if (name==='sprite') sprite(icons[name],1,1,{...palette,m:'#ffe388',g:'#ff9a42',v:'#e75630',t:'#912654'});
  else sprite(icons[name],1,1,palette);
}

function wordmark(canvas) {
  const g = canvas.getContext('2d');
  const glyphs = {
    S:[31,24,24,31,3,3,31],M:[17,27,31,31,21,17,17],
    E:[31,24,24,30,24,24,31],N:[17,25,29,31,23,19,17],
    G:[31,24,24,27,27,27,31],I:[15,6,6,6,6,6,15]
  };
  // Three speed stripes lead into the wordmark.
  ['#ff8878','#ffc669','#76d9fe'].forEach((c,n)=>{
    g.fillStyle=c;
    for(let j=0;j<7;j++) g.fillRect((6-j)*2+n*7,1+j*3,5,3);
  });
  let x=40;
  for(const [index,ch] of [...'SMS ENGINE'].entries()) {
    if(ch===' '){x+=6;continue;}
    const width=ch==='I'?4:5;
    glyphs[ch].forEach((bits,r)=>{
      for(let c=0;c<width;c++) if(bits & 1<<(width-1-c)){
        g.fillStyle=index<3?'#657baf':'#3161b2';
        g.fillRect(x+c*3,3+r*3,4,3);
        g.fillStyle=index<3?'#f6f8ff':'#83dfff';
        g.fillRect(x+c*3,1+r*3,4,3);
      }
    });
    x+=width*3+4;
  }
}
