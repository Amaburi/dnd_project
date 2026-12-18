from playwright.sync_api import sync_playwright
from pathlib import Path
import os
with sync_playwright() as p:
    b=p.chromium.launch(executable_path=os.getenv("CHROME"))
    for w in (320,1366):
        s=b.new_page(viewport={"width":w,"height":820},reduced_motion="reduce")
        s.set_default_timeout(3500)
        errors=[]
        s.on('pageerror',lambda e:errors.append(str(e)))
        s.goto(Path('dist/index.html').resolve().as_uri())
        def click(n):s.get_by_role("button",name=n,exact=True).first.click()
        def state():return s.evaluate("JSON.parse(localStorage.getItem('ashwoven.9.auto'))")
        click("Petualangan baru")
        click("Mulai perjalanan")
        click("Lewati prolog")
        click("Peta")
        assert "Rute" in s.locator(".mapKey").inner_text()
        click("Velis")
        assert "12 jam" in s.locator(".legacy").inner_text()
        s.screenshot(path="/tmp/route%d.jpg"%w)
        s.get_by_role("button",name="Berlayar ke Velis").click()
        assert state()["trip"]["port"]==2
        assert "Velis" in s.locator('.chart [aria-current]').inner_text()
        click("Ceritakan masa lalumu.")
        assert "jangkar" in s.locator(".exchange").inner_text()
        click("Pasar")
        click("Jual")
        s.get_by_role("button",name="Jual ramuan").click()
        click("Beli")
        click("Boleh kurang?")
        assert state()["bargain"]["discount"]
        s.get_by_role("button",name="Beli bekal").click()
        assert state()["ledger"]["coins"]==2 and not state()["bargain"]["discount"]
        assert s.locator("dialog").evaluate("d=>d.scrollWidth<=d.clientWidth+1")
        s.screenshot(path="/tmp/bazaar%d.jpg"%w)
        click("Tutup")
        s.reload()
        click("Lanjutkan · Nara")
        click("Peta")
        assert "Velis" in s.locator('.chart [aria-current]').inner_text()
        assert not errors,errors
        print("PASS route, story, haggle, buy and restore",w)
        s.close()
