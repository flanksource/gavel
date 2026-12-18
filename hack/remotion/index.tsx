import React from 'react';
import { AbsoluteFill, Composition, interpolate, registerRoot, useCurrentFrame, useVideoConfig } from 'remotion';

const scenes = {
  Download: ['Extensions', 'Download extension.zip', 'Extract to Gavel', 'Gavel / manifest.json'],
  Extensions: ['New tab', 'chrome://extensions', 'Open address', 'Extensions'],
  Developer: ['Extensions', 'Developer mode', 'Enable', 'Developer mode   ✓'],
  Unpacked: ['Extensions', 'Load unpacked', 'Select Gavel folder', 'Gavel    •    Installed'],
  Project: ['Gavel settings', 'Choose project', 'Website', 'Enable for this site   ✓'],
  Bookmarks: ['Browser menu', 'Bookmarks', 'Show bookmarks bar', 'Bookmarks bar visible'],
  Drag: ['Gavel setup', 'Comment with Gavel', 'Drag to bookmarks bar', 'Comment with Gavel'],
  Navigate: ['New tab', 'example.org', 'Open website', 'Example website'],
  Activate: ['Example website', 'Comment with Gavel', 'Choose project', 'Pick element'],
  Comment: ['Example website', 'Pick element', 'Get started', 'Post comment'],
};
type Scene = keyof typeof scenes;
const blue = '#2559cc';
const unclipped = {extrapolateLeft: 'clamp', extrapolateRight: 'clamp'} as const;

function Pointer({scene}: {scene: Scene}) {
  const time = useCurrentFrame() / useVideoConfig().fps;
  const drag = scene === 'Drag';
  const start = scene === 'Activate' ? [192, 135] : scene === 'Extensions' || scene === 'Navigate' ? [310, 86] :
    scene === 'Developer' ? [847,208] : scene === 'Comment' ? [752,246] : scene === 'Unpacked' ? [173,290] : [430, 278];
  const end = drag ? [194, 135] : scene === 'Comment' ? [237,362] : scene === 'Activate' ? [725,316] : scene === 'Developer' ? [847,208] : [525, 365];
  const at = (axis: number) => interpolate(time, [0, 1, 1.4, 2.8, 3.2, 4.5], [axis ? 416 : 740, start[axis], start[axis], end[axis], end[axis], axis ? 416 : 730], unclipped);
  return <div style={{position:'absolute', left:at(0), top:at(1), filter:'drop-shadow(0 3px 4px #15274644)'}}>
    {drag && time >= 1.2 && time < 3 && <div style={{position:'absolute', left:18, top:12, background:blue, color:'white', padding:12, borderRadius:9, whiteSpace:'nowrap'}}>Comment with Gavel</div>}
    {(scene === 'Developer' ? [1] : [1, 2.8]).map(t => <div key={t} style={{position:'absolute', borderRadius:'50%', width:84,height:84,left:-42,top:-42,border:'4px solid '+blue, opacity:interpolate(time-t,[0,.1,.55],[0,1,0],unclipped), transform:'scale('+interpolate(time-t,[0,.55],[.1,1],unclipped)+')'}}/>)}
    <svg width="40" height="48" viewBox="0 0 40 48"><path stroke="white" strokeWidth="3" fill="#122341" d="M3 3 L34 27 L20 28 L27 41 L19 45 L12 31 L3 40 Z"/></svg>
  </div>;
}

function Website({time, picking}: {time:number; picking:boolean}) {
  const picked = picking && time >= 2.8;
  const opening = interpolate(time,[1,1.45],[0,1],unclipped);
  return <>
    <div style={{padding:60}}>
      <b style={{fontSize:36}}>Example website</b>
      <p style={{color:'#516687'}}>Start a new project in minutes.</p>
      <div style={{background:blue,color:'white',padding:18,borderRadius:10,width:210,textAlign:'center',outline:picking && time>2.25?'4px solid #18b792':'none',outlineOffset:5}}>Get started</div>
    </div>
    <div style={{position:'absolute',right:30,top:148,width:350,height:350,padding:24,background:'white',boxShadow:'-8px 0 24px #213e601c',opacity:picking?1:opening}}>
      <b>Gavel comments</b>
      <div style={{marginTop:20,padding:12,borderRadius:8,background:'#edf2fa'}}>{picking?'Pick element': 'Project'}</div>
      {picking ? picked && <>
        <p style={{fontSize:18}}>Comment on “Get started”</p>
        <div style={{border:'2px solid '+blue,borderRadius:8,padding:12,height:60}}>{'Use a clearer label'.slice(0,Math.floor((time-2.8)*18))}</div>
        <div style={{marginTop:16,background:blue,color:'white',borderRadius:8,padding:12}}>Post comment</div>
      </> : <div style={{padding:14,border:'1px solid #b9cbe4',marginTop:12,borderRadius:8}}>{time>2.8?'Website   ✓':'Choose project    ▾'}</div>}
      {!picking && time>2.8 && <p style={{color:blue}}>Pick element</p>}
    </div>
  </>;
}

function Extensions({developer, time}: {developer:boolean; time:number}) {
  const enabled = !developer || time>1;
  return <div style={{padding:40}}>
    <div style={{display:'flex',justifyContent:'space-between',alignItems:'center'}}>
      <b style={{fontSize:30}}>Extensions</b>
      <div style={{display:'flex',gap:18}}>Developer mode
        <div style={{width:58,borderRadius:24,background:enabled?blue:'#abb7ca',padding:4}}>
          <div style={{borderRadius:16,height:24,width:24,background:'white',marginLeft:enabled?26:0}}/>
        </div>
      </div>
    </div>
    {enabled && <div style={{marginTop:34,padding:15,color:blue,border:'2px solid',borderRadius:32,width:210,textAlign:'center'}}>Load unpacked</div>}
    {!developer && time>1 && <div style={{position:'absolute',left:318,top:240,background:'white',padding:25,borderRadius:16,width:405,boxShadow:'0 6px 30px #132c5730'}}>
      <b>Gavel</b>　 /　 manifest.json
      <div style={{background:time>3?'#126348':blue,color:'white',marginTop:35,padding:14,borderRadius:9,textAlign:'center'}}>{time>3?'✓ Gavel installed':'Select folder'}</div>
    </div>}
  </div>;
}

function Browser({scene}: {scene: Scene}) {
  const time = useCurrentFrame() / useVideoConfig().fps;
  const [heading, first, second, result] = scenes[scene];
  const active = time >= 1.2, done = time >= 3;
  const address = scene === 'Navigate' || scene === 'Extensions';
  const bar = scene === 'Activate' || scene === 'Comment' || scene === 'Drag' && done;
  const card = {borderRadius:12, padding:'14px 22px', width:380, margin:'18px auto', textAlign:'center' as const};
  return <AbsoluteFill style={{background:'linear-gradient(125deg,#e1edff,#c2d5ef)',padding:30,font:'22px Arial',color:'#182d50'}}>
    <div style={{background:'white',borderRadius:20,overflow:'hidden',height:'100%',boxShadow:'0 10px 24px #15357025'}}>
      <div style={{background:'#edf2fa',padding:'16px 24px',display:'flex',alignItems:'center',gap:10}}>
        {['#ff817a','#ffc861','#5dc8a8'].map(color=><div key={color} style={{background:color,width:14,height:14,borderRadius:10}}/>)}
        <div style={{background:'white',borderRadius:30,padding:'9px 26px',flex:1,marginLeft:18,color:'#516687'}}>{address && active ? first : heading === 'Extensions' ? 'chrome://extensions' : heading === 'Example website' ? 'example.org' : heading}</div>
        <b style={{color:blue}}>•••</b>
      </div>
      <div style={{height:45,borderBottom:'1px solid #dde5ef',padding:'9px 25px',fontSize:20,color:blue}}>{bar && '★  Comment with Gavel'}</div>
      {scene==='Activate' || scene==='Comment' ? <Website time={time} picking={scene==='Comment'}/> :
        scene==='Developer' || scene==='Unpacked' ? <Extensions time={time} developer={scene==='Developer'}/> : <>
      <div style={{textAlign:'center',marginTop:29,fontWeight:700,fontSize:31}}>{done && address ? result : heading}</div>
      <div style={{...card,background:active?'#eff5ff':blue,color:active?blue:'white'}}>{first}</div>
      <div style={{...card,background:active?'#e3edff':'#f3f6fa',border:'2px solid '+(active?blue:'#e5ebf3'),opacity:active?1:.45}}>{second}</div>
      {done && <div style={{...card,background:'#daf6eb',color:'#126348',fontWeight:600}}>{result}</div>}
      </>}
    </div>
    <Pointer scene={scene}/>
  </AbsoluteFill>;
}

function Root() {
  return <>{(Object.keys(scenes) as Scene[]).map(scene=><Composition key={scene} id={scene} component={Browser} defaultProps={{scene}} durationInFrames={100} fps={20} width={960} height={540}/>)}</>;
}
registerRoot(Root);
