import os,sys,time,statistics
from pathlib import Path
from playwright.sync_api import sync_playwright
with sync_playwright() as p:
 b=p.chromium.launch(executable_path=os.getenv('CHROME'))
 times={path:[] for path in sys.argv[1:]}
 for i in range(5):
  for path in list(times)[::1 if i%2==0 else -1]:
   s=b.new_page(viewport=dict(width=1366,height=768))
   start=time.perf_counter()
   s.goto(Path(path).resolve().as_uri(),wait_until='load',timeout=60000)
   s.get_by_role('button',name='Petualangan baru').wait_for()
   s.evaluate("()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(()=>r(true))))")
   times[path].append(round((time.perf_counter()-start)*1000))
   print(path,times[path][-1],flush=True)
   s.close()
 for path,ms in times.items():print(path,statistics.median(ms))
