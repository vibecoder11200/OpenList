import{$i as e,Ca as t,En as n,Ji as r,Oa as i,On as a,Wi as o,Xi as s,Yi as c,_i as l,ba as u,ha as d,ia as f,ka as p,ra as m,sa as h,ua as g,ya as _,yt as v}from"./store-DG3P5s-F.js";import{S as y,V as b,_ as x,h as S,m as C,p as w}from"./tb-BFx3xnPG.js";import{J as T,U as E}from"./media_api-CaZR5ZWq.js";import{a as D,n as O,r as k}from"./OpenWithPlayer-BAi0D2Td.js";var A=m(`<div style="position:absolute;top:calc(100% + 6px);left:0;z-index:1200;min-width:200px;max-height:340px;overflow-y:auto;padding:5px;border-radius:10px;box-shadow:0 12px 32px rgba(0,0,0,0.35)">`),j=m(`<div style=position:relative;display:inline-flex><style>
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
      </style><div style=display:inline-flex;align-items:stretch;border-radius:8px;overflow:hidden;box-shadow:none><button class="media-split-btn media-split-btn--main"></button><button class="media-split-btn media-split-btn--caret"aria-label=选择播放器 title=选择播放器>`),M=m(`<span style=font-size:10px;opacity:0.8>（不支持）`),N=m(`<button style="width:100%;display:flex;align-items:center;gap:8px;padding:8px 10px;border:none;border-radius:7px;font-size:13px;text-align:left"><span style=flex:1>`),P=`media-play-target`,F=e=>{switch(e){case`browser`:return C;case`vlc`:return w;case`emby`:return y;default:return b}},I=r=>{let{colorMode:m}=l(),y=_(()=>m()===`dark`),b=()=>O(v()),C=(()=>{try{return localStorage.getItem(P)??`browser`}catch{return`browser`}})(),w=()=>[{id:`browser`,name:`浏览器播放`,browser:!0,disabled:!!r.browserUnsupported},...b().map(e=>({id:e.id,name:e.name,browser:!1,disabled:!1}))],[I,L]=t((e=>w().some(t=>t.id===e&&!t.disabled))(C)?C:w().find(e=>!e.browser&&!e.disabled)?.id??(r.browserUnsupported?``:`browser`)),[R,z]=t(!1),[B,V]=t(null),[H,U]=t(null),W=null,G,K=()=>b().find(e=>e.id===I()),q=()=>I()?I()===`browser`?r.browserUnsupported?`选择播放器`:`浏览器播放`:`播放器播放`:`选择播放器`,J=async()=>{if(r.path){let e=await E({path:r.path});return e.code!==200||!e.data?(n.error(e.message||`获取直链失败`),null):T(e.data.url)}if(!r.itemId)return n.error(`缺少媒体信息`),null;let e=await E({id:r.itemId,episode:r.episode});return e.code!==200||!e.data?(n.error(e.message||`获取直链失败`),null):T(e.data.url)},Y=async()=>{if(H())return H();try{let e=await(await fetch(`${a}/@emby/System/Info/Public`)).json();if(e?.Id)return U(String(e.Id)),String(e.Id)}catch{}return null},X=()=>{I()===`browser`||W||(W=I()===`emby`?Y().finally(()=>{W=null}):J().then(e=>(e&&V(e),e)).finally(()=>{W=null}))},Z=(e,t,n,i)=>{window.location.href=k(e,{durl:t,name:r.name??`media`,serverId:n,itemId:i})},Q=async()=>{if(I()===`browser`){if(r.browserUnsupported){n.error(r.unsupportedHint||`该文件无法在浏览器内播放，请选择本地播放器`),z(!0);return}r.onBrowserPlay();return}let e=K();if(!e){if(r.browserUnsupported){n.error(r.unsupportedHint||`没有可用的本地播放器，请先下载该文件`),z(!0);return}r.onBrowserPlay();return}if(e.id===`emby`){if(!r.itemId){n.error(`缺少媒体信息`);return}let t=H();if(t){Z(e.scheme,``,t,r.itemId);return}let i=await Y();if(!i){n.error(`无法获取 Emby 服务器 ID`);return}Z(e.scheme,``,i,r.itemId);return}let t=B();if(t){Z(e.scheme,t);return}let i=await J();i&&(V(i),Z(e.scheme,i))},$=e=>{let t=w().find(t=>t.id===e);if(!t||t.disabled)n.error(r.unsupportedHint||`该文件无法在浏览器内播放，请选择本地播放器`);else{L(e),V(null),z(!1);try{localStorage.setItem(P,e)}catch{}}};return p(()=>{let e=e=>{G&&!G.contains(e.target)&&z(!1)};document.addEventListener(`click`,e),i(()=>document.removeEventListener(`click`,e))}),(()=>{var t=j(),n=t.firstChild.nextSibling,r=n.firstChild,i=r.nextSibling,a=G;return typeof a==`function`?f(a,t):G=t,r.addEventListener(`focus`,X),r.addEventListener(`mouseenter`,X),r.$$click=Q,c(r,d(o,{get component(){return F(I())},size:17}),null),c(r,q,null),i.$$click=e=>{e.stopPropagation(),z(!R())},c(i,d(x,{size:15})),c(t,d(g,{get when(){return R()},get children(){var t=A();return c(t,d(h,{get each(){return w()},children:t=>(()=>{var n=N(),r=n.firstChild;return n.$$click=()=>$(t.id),c(n,d(o,{get component(){return F(t.id)},size:15}),r),c(r,()=>t.name),c(n,d(g,{get when(){return t.disabled},get children(){return M()}}),null),c(n,d(g,{get when(){return s(()=>I()===t.id)()&&!t.disabled},get children(){return d(S,{size:14})}}),null),u(r=>{var i=I()===t.id?y()?`rgba(255,255,255,0.08)`:`rgba(0,0,0,0.05)`:`transparent`,a=y()?`#e2e8f0`:`#1e293b`,o=t.disabled?`not-allowed`:`pointer`,s=t.disabled?.45:1;return i!==r.e&&e(n,`background`,r.e=i),a!==r.t&&e(n,`color`,r.t=a),o!==r.a&&e(n,`cursor`,r.a=o),s!==r.o&&e(n,`opacity`,r.o=s),r},{e:void 0,t:void 0,a:void 0,o:void 0}),n})()})),u(n=>{var r=y()?`rgba(20,26,40,0.98)`:`#fff`,i=`1px solid ${y()?`rgba(255,255,255,0.1)`:`rgba(0,0,0,0.08)`}`;return r!==n.e&&e(t,`background`,n.e=r),i!==n.t&&e(t,`border`,n.t=i),n},{e:void 0,t:void 0}),t}}),null),u(t=>e(n,`background`,D())),t})()};r([`click`]);export{I as t};