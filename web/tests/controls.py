"""Exercise the primary navigation and check accessible controls in both languages."""
import os
from pathlib import Path
from playwright.sync_api import sync_playwright

with sync_playwright() as p:
    b = p.chromium.launch(executable_path=os.getenv("CHROME"))
    for width in [320, 390, 1366]:
        s = b.new_page(viewport={"width":width, "height":844}, reduced_motion="reduce")
        s.set_default_timeout(4000)
        errors = []
        s.on("pageerror", lambda e: errors.append(str(e)))
        s.goto(Path("dist/index.html").resolve().as_uri())

        def audit():
            bad = s.evaluate("""()=>[...document.querySelectorAll('button,summary')].filter(e=>e.offsetWidth&&!(e.innerText.trim()||e.ariaLabel||e.title||e.querySelector('img[alt]'))).map(e=>e.outerHTML.slice(0,100))""")
            assert not bad, bad
            assert not errors, errors
            assert s.evaluate("document.documentElement.scrollWidth<=innerWidth")

        def click(name):
            s.get_by_role("button", name=name, exact=True).first.click()

        audit()
        click("Bunyi lonceng")
        click("Petualangan baru")
        audit()
        click("Mulai perjalanan")
        click("Siapa aku?")
        click("Ikuti jejak anak itu")
        click("Dekati menara")
        audit()
        for panels, close in [(["Karakter","Tas","Rombongan","Ekspresi","Peta","Kronik","Simpan & muat"],"Tutup"),
                              (["Character","Bag","Party","Expressions","Map"],"Close")]:
            for panel in panels:
                click(panel)
                s.locator("dialog").wait_for()
                audit()
                click(close)
            click("ID" if close=="Tutup" else "EN")
        click("Menu")
        click("Lanjutkan · Nara")
        audit()
        print("PASS controls", width)
        s.close()
