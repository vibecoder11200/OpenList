(function(){System.register([`./store-legacy-ckEiGnLj.js`,`./tb-legacy-C99lrY0s.js`,`./media_api-legacy-CoM49_yQ.js`,`./OpenWithPlayer-legacy-DaQXnlNn.js`],function(e,t){var n,r,i,a,o,s,c,l,u,d,f,p,m,h,g,_,v,y,b,x,S,C,w,T,E,D,O,k,A,j,M,N,P,F,I,L;return{setters:[function(e){n=e.$i,r=e.Ca,i=e.En,a=e.Ji,o=e.Oa,s=e.On,c=e.Wi,l=e.Xi,u=e.Yi,d=e._i,f=e.ba,p=e.ha,m=e.ia,h=e.ka,g=e.ra,_=e.sa,v=e.ua,y=e.ya,b=e.yt},function(e){x=e.S,S=e.V,C=e._,w=e.h,T=e.m,E=e.p},function(e){D=e.J,O=e.U},function(e){k=e.a,A=e.n,j=e.r}],execute:function(){M=g(`<div style="position:absolute;top:calc(100% + 6px);left:0;z-index:1200;min-width:200px;max-height:340px;overflow-y:auto;padding:5px;border-radius:10px;box-shadow:0 12px 32px rgba(0,0,0,0.35)">`),N=g(`<div style=position:relative;display:inline-flex><style>
        .media-split-btn {
          appearance: none;
          -webkit-appearance: none;
          border: 0;
          margin: 0;
          background: transparent;
          color: #fff;
          font-family: inherit;
          font-size: 14px;
          font-weight: 600;
          line-height: 1.2;
          display: flex;
          align-items: center;
          justify-content: center;
          cursor: pointer;
          box-shadow: none;
          outline: none;
        }
        .media-split-btn:hover,
        .media-split-btn:focus,
        .media-split-btn:active {
          background: rgba(255, 255, 255, 0.1);
          box-shadow: none;
          outline: none;
        }
        .media-split-btn--main {
          gap: 8px;
          padding: 10px 18px;
        }
        .media-split-btn--caret {
          width: 26px;
          flex: 0 0 26px;
          padding: 0;
          border-left: 1px solid rgba(255, 255, 255, 0.22);
        }
      </style><div style=display:inline-flex;align-items:stretch;border-radius:8px;overflow:hidden;box-shadow:none><button class="media-split-btn media-split-btn--main"></button><button class="media-split-btn media-split-btn--caret"aria-label=选择播放器 title=选择播放器>`),P=g(`<span style=font-size:10px;opacity:0.8>（不支持）`),F=g(`<button style="width:100%;display:flex;align-items:center;gap:8px;padding:8px 10px;border:none;border-radius:7px;font-size:13px;text-align:left"><span style=flex:1>`),I=`media-play-target`,L=e=>{switch(e){case`browser`:return T;case`vlc`:return E;case`emby`:return x;default:return S}},e(`t`,e=>{let{colorMode:t}=d(),a=y(()=>t()===`dark`),g=()=>A(b()),x=(()=>{try{return localStorage.getItem(I)??`browser`}catch{return`browser`}})(),S=()=>[{id:`browser`,name:`浏览器播放`,browser:!0,disabled:!!e.browserUnsupported},...g().map(e=>({id:e.id,name:e.name,browser:!1,disabled:!1}))],[T,E]=r((e=>S().some(t=>t.id===e&&!t.disabled))(x)?x:S().find(e=>!e.browser&&!e.disabled)?.id??(e.browserUnsupported?``:`browser`)),[R,z]=r(!1),[B,V]=r(null),[H,U]=r(null),W=null,G,K=()=>g().find(e=>e.id===T()),q=()=>T()?T()===`browser`?e.browserUnsupported?`选择播放器`:`浏览器播放`:`播放器播放`:`选择播放器`,J=async()=>{if(e.path){let t=await O({path:e.path});return t.code!==200||!t.data?(i.error(t.message||`获取直链失败`),null):D(t.data.url)}if(!e.itemId)return i.error(`缺少媒体信息`),null;let t=await O({id:e.itemId,episode:e.episode});return t.code!==200||!t.data?(i.error(t.message||`获取直链失败`),null):D(t.data.url)},Y=async()=>{if(H())return H();try{let e=await(await fetch(`${s}/@emby/System/Info/Public`)).json();if(e?.Id)return U(String(e.Id)),String(e.Id)}catch{}return null},X=()=>{T()===`browser`||W||(W=T()===`emby`?Y().finally(()=>{W=null}):J().then(e=>(e&&V(e),e)).finally(()=>{W=null}))},Z=(t,n,r,i)=>{window.location.href=j(t,{durl:n,name:e.name??`media`,serverId:r,itemId:i})},Q=async()=>{if(T()===`browser`){if(e.browserUnsupported){i.error(e.unsupportedHint||`该文件无法在浏览器内播放，请选择本地播放器`),z(!0);return}e.onBrowserPlay();return}let t=K();if(!t){if(e.browserUnsupported){i.error(e.unsupportedHint||`没有可用的本地播放器，请先下载该文件`),z(!0);return}e.onBrowserPlay();return}if(t.id===`emby`){if(!e.itemId){i.error(`缺少媒体信息`);return}let n=H();if(n){Z(t.scheme,``,n,e.itemId);return}let r=await Y();if(!r){i.error(`无法获取 Emby 服务器 ID`);return}Z(t.scheme,``,r,e.itemId);return}let n=B();if(n){Z(t.scheme,n);return}let r=await J();r&&(V(r),Z(t.scheme,r))},$=t=>{let n=S().find(e=>e.id===t);if(!n||n.disabled)i.error(e.unsupportedHint||`该文件无法在浏览器内播放，请选择本地播放器`);else{E(t),V(null),z(!1);try{localStorage.setItem(I,t)}catch{}}};return h(()=>{let e=e=>{G&&!G.contains(e.target)&&z(!1)};document.addEventListener(`click`,e),o(()=>document.removeEventListener(`click`,e))}),(()=>{var e=N(),t=e.firstChild.nextSibling,r=t.firstChild,i=r.nextSibling,o=G;return typeof o==`function`?m(o,e):G=e,r.addEventListener(`focus`,X),r.addEventListener(`mouseenter`,X),r.$$click=Q,u(r,p(c,{get component(){return L(T())},size:17}),null),u(r,q,null),i.$$click=e=>{e.stopPropagation(),z(!R())},u(i,p(C,{size:15})),u(e,p(v,{get when(){return R()},get children(){var e=M();return u(e,p(_,{get each(){return S()},children:e=>(()=>{var t=F(),r=t.firstChild;return t.$$click=()=>$(e.id),u(t,p(c,{get component(){return L(e.id)},size:15}),r),u(r,()=>e.name),u(t,p(v,{get when(){return e.disabled},get children(){return P()}}),null),u(t,p(v,{get when(){return l(()=>T()===e.id)()&&!e.disabled},get children(){return p(w,{size:14})}}),null),f(r=>{var i=T()===e.id?a()?`rgba(255,255,255,0.08)`:`rgba(0,0,0,0.05)`:`transparent`,o=a()?`#e2e8f0`:`#1e293b`,s=e.disabled?`not-allowed`:`pointer`,c=e.disabled?.45:1;return i!==r.e&&n(t,`background`,r.e=i),o!==r.t&&n(t,`color`,r.t=o),s!==r.a&&n(t,`cursor`,r.a=s),c!==r.o&&n(t,`opacity`,r.o=c),r},{e:void 0,t:void 0,a:void 0,o:void 0}),t})()})),f(t=>{var r=a()?`rgba(20,26,40,0.98)`:`#fff`,i=`1px solid ${a()?`rgba(255,255,255,0.1)`:`rgba(0,0,0,0.08)`}`;return r!==t.e&&n(e,`background`,t.e=r),i!==t.t&&n(e,`border`,t.t=i),t},{e:void 0,t:void 0}),e}}),null),f(e=>n(t,`background`,k())),e})()}),a([`click`])}}})})();