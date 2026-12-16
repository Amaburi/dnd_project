from playwright.sync_api import sync_playwright
from pathlib import Path
import os
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.getenv('CHROME'))
 s=b.new_page(viewport={'width':390,'height':844})
 s.set_default_timeout(5000)
 s.on('pageerror',lambda e:print(str(e)[:120]))
 s.goto(Path('dist/index.html').resolve().as_uri())
 s.evaluate("v=>localStorage.setItem('ashwoven.8.auto',v)",Path('tests/v8.json').read_text())
 s.reload()
 def click(a):s.get_by_role('button',name=a).first.click()
 click('Lanjutkan · Nara')
 click('Kitab Pasang')
 assert '1/20' in s.locator('dialog').inner_text()
 seen=set()
 for i in range(4):
  s.locator('dialog .routes button').nth(i).click()
  for j in range(5):
   s.locator('.bestiary button').nth(j).click()
   seen.add(s.locator('section.tome>.beast').evaluate("e=>getComputedStyle(e).backgroundImage.startsWith('url(\"data:image')?e.className:''"))
 assert len(seen)==20 and '' not in seen
 s.screenshot(path='/tmp/t9.jpg')
 click('Tutup')
 click('Kemah & pasar')
 click('Pedagang')
 click('Jual ramuan')
 click('Beli bekal')
 s.locator('dialog').get_by_role('button',name='Kemah',exact=True).click()
 click('Lyra')
 click('Bernyanyi')
 s.screenshot(path='/tmp/c9.jpg')
 click('Tutup')
 click('Kronik')
 click('Ujian')
 click('Mulai ujian')
 assert '4/5' in s.locator('.vitals').inner_text()
 print('PASS')
