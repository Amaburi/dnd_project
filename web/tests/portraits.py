import os
from playwright.sync_api import sync_playwright
from pathlib import Path
with sync_playwright() as p:
 b=p.chromium.launch(executable_path=os.getenv("CHROME"),args=['--no-sandbox'])
 s=b.new_page(viewport=dict(width=390,height=844))
 s.set_default_timeout(3500)
 s.on('pageerror',lambda e: print(str(e)[:130]))
 s.goto(Path('dist/index.html').resolve().as_uri())
 def click(x):s.get_by_role('button',name=x,exact=True).click()
 def snap(x):
  s.wait_for_timeout(450)
 click('Petualangan baru');s.get_by_role('combobox',name='Ras').select_option('Tabaxi');click('Ras');snap('race');click('Kelas');snap('class');click('Unggah')
 for i in range(8):
  assert s.get_by_role('button',name='Mulai perjalanan').is_disabled()
  s.locator('.slots input').nth(i).set_input_files('src/art/nara.webp')
  s.wait_for_function('n=>document.querySelectorAll(".slots img").length===n',arg=i+1)
 click('Mulai perjalanan');click('Lewati prolog');click('Periksa kunci');s.reload();click('Lanjutkan · Nara')
 assert s.locator('.hero img').count()==1
 click('Peta');click('Velis');snap('map');click('Tutup');click('Karakter');snap('sheet');click('Tutup');click('Bunyi lonceng');click('Buka pintu');snap('fight');click('Tas');snap('bag');print('OK')
