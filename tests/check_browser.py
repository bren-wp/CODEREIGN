"""Required real Chromium browser acceptance on the extracted website ZIP.

Uses the hosted runner's Chrome/ChromeDriver through the standard WebDriver
HTTP API. No browser package installation, external pages, or user data.
"""
import contextlib
import functools
import http.server
import importlib.util
import json
import os
from pathlib import Path
import shutil
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
import zipfile

sys.dont_write_bytecode=True
ROOT=Path(__file__).resolve().parents[1]
def locate_driver():
    directory=os.environ.get("CHROMEWEBDRIVER","")
    configured=Path(directory)/"chromedriver" if directory else None
    driver=shutil.which("chromedriver") or (str(configured) if configured and configured.is_file() else None)
    if not driver:raise RuntimeError("ChromeDriver unavailable: real browser acceptance cannot pass")
    return driver

def wait_for(predicate,description,seconds=15):
    end=time.monotonic()+seconds
    while time.monotonic()<end:
        result=predicate()
        if result:return result
        time.sleep(.08)
    raise AssertionError(f"Timed out: {description}")

class Driver:
    def __init__(self,port):self.base=f"http://127.0.0.1:{port}";self.session=None
    def request(self,method,path,body=None):
        data=json.dumps(body).encode() if body is not None else None
        req=urllib.request.Request(self.base+path,data=data,method=method,headers={"Content-Type":"application/json"})
        with urllib.request.urlopen(req,timeout=30) as f:return json.load(f)["value"]
    def command(self,path,body=None,method="POST"):
        return self.request(method,f"/session/{self.session}"+path,body)
    def js(self,script,*args):
        return self.command("/execute/sync",{"script":script,"args":list(args)})
    def cdp(self,cmd,params):
        return self.command("/goog/cdp/execute",{"cmd":cmd,"params":params})
    def click(self,selector):
        match=self.command("/element",{"using":"css selector","value":selector})
        self.command("/element/"+match["element-6066-11e4-a52e-4f735466cecf"]+"/click",{})
    def navigate(self,url):
        self.command("/url",{"url":url})
    def downloads(self,path):
        self.cdp("Page.setDownloadBehavior",{"behavior":"allow","downloadPath":str(path)})
    def logs(self,kind):return self.command("/log",{"type":kind})

class QuietServer(http.server.SimpleHTTPRequestHandler):
    def log_message(self,*args):pass

def substitute(template,project,holder,year):
    return template.replace(b"[year]",year.encode()).replace(b"[rights holder]",holder.encode()).replace(b"[project or precisely identified material]",project.encode())

def check_page(driver,site,url,download_dir,codes):
    driver.downloads(download_dir)
    driver.navigate(url)
    wait_for(lambda:driver.js("return !document.querySelector('#fields').disabled"),"form initialization")
    assert driver.js("return document.querySelectorAll('select[name=licenseLanguage] option').length")==26
    driver.click("#lang");assert driver.js("return document.documentElement.lang")=="hr"
    driver.click("#lang");assert driver.js("return document.documentElement.lang")=="en"
    project="Projekt Čć — <example>"
    holder="Example & Sons / صاحب الحقوق"
    year="2026"
    for index,code in enumerate(codes):
        # Chromium limits bulk automatic downloads per document. Simulate independent visits.
        if index and index%5==0:
            driver.navigate(url)
            wait_for(lambda:driver.js("return !document.querySelector('#fields').disabled"),"form reinitialization")
        driver.js("""const f=document.querySelector('#form');
          f.elements.licenseLanguage.value=arguments[0];
          f.elements.project.value=arguments[1];
          f.elements.holder.value=arguments[2];
          f.elements.year.value=arguments[3];
          f.dispatchEvent(new Event('input',{bubbles:true}));""",code,project,holder,year)
        driver.click("#form button[type=submit]")
        assert driver.js("return !document.querySelector('#preview').hidden")
        assert driver.js("return document.querySelector('#preview').lang")==code
        assert driver.js("return document.querySelector('#preview').dir")==("rtl" if code=="ar" else "ltr")
        assert driver.js("return document.querySelector('#preview').children.length")==0
        text=site/("mitcrl-noai-standalone-draft.txt" if code=="en" else f"standalone/{code}.txt")
        expected=substitute(text.read_bytes(),project,holder,year)
        assert driver.js("return document.querySelector('#preview').textContent").encode()==expected
        f=download_dir/f"MITCRL-LICENSE-DRAFT-{code}.txt"
        # A visible user-activated fallback also works if automatic download is throttled.
        try:wait_for(lambda:f.is_file(),f"automatic download {code}",seconds=5)
        except AssertionError:
            driver.click("#download-retry")
            wait_for(lambda:f.is_file(),f"manual download {code}")
        wait_for(lambda:f.read_bytes()==expected,f"exact download {code}")
        assert driver.js("return !document.querySelector('#download-retry').hidden")
        # Simulated adoption: the only added artifact in a clean project is LICENSE.
        with tempfile.TemporaryDirectory() as project_dir:
            target=Path(project_dir)/"LICENSE"
            shutil.copyfile(f,target)
            assert list(Path(project_dir).iterdir())==[target]
            assert target.read_bytes()==expected
        f.unlink()
    # Invalid field must not generate a preview or download.
    driver.js("""const f=document.querySelector('#form');f.elements.project.value='[rights holder]';
       f.dispatchEvent(new Event('input',{bubbles:true}));""")
    driver.click("#form button[type=submit]")
    assert driver.js("return document.querySelector('#preview').hidden && document.querySelector('#download-retry').hidden")
    assert driver.js("return document.querySelector('#status').textContent")=="Check the project, holder and year."
    assert not list(download_dir.iterdir())
    # Browser-internal UI resources (chrome://) are not external network requests.
    # Any HTTP(S) request beyond the loopback test server must fail.
    for entry in driver.logs("performance"):
        message=json.loads(entry["message"])["message"]
        if message.get("method")!="Network.requestWillBeSent":continue
        resource=message["params"]["request"]["url"]
        assert resource.startswith(("file:","http://127.0.0.1:","blob:","data:","about:","chrome://","chrome-untrusted://")),resource
    print(f"PASS Chromium {url.split(':')[0]}: {len(codes)} exact personalized downloads, locale switch, RTL, invalid input and local-only requests",flush=True)

def main():
    executable=locate_driver()
    with tempfile.TemporaryDirectory() as work:
        work=Path(work)
        spec=importlib.util.spec_from_file_location("package",ROOT/"scripts/package_website.py")
        package=importlib.util.module_from_spec(spec);spec.loader.exec_module(package)
        archive=work/"website.zip";package.package(archive)
        site=work/"site";site.mkdir()
        with zipfile.ZipFile(archive) as z:
            for name in z.namelist():
                target=(site/name).resolve()
                assert target.is_relative_to(site)
                target.parent.mkdir(parents=True,exist_ok=True)
                target.write_bytes(z.read(name))
        downloads=work/"downloads";downloads.mkdir()
        codes=[line.split("\t")[0] for line in (ROOT/"docs/licenses/languages.tsv").read_text().splitlines()]
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0));port=sock.getsockname()[1]
        server=http.server.ThreadingHTTPServer(("127.0.0.1",0),functools.partial(QuietServer,directory=site))
        thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
        driver=Driver(port)
        with (work/"driver.log").open("w+") as log:
            proc=subprocess.Popen([executable,f"--port={port}","--allowed-ips=127.0.0.1"],stdout=log,stderr=subprocess.STDOUT)
            try:
                def ready():
                    if proc.poll() is not None:raise RuntimeError("ChromeDriver exited")
                    try:return driver.request("GET","/status").get("ready")
                    except (OSError,urllib.error.URLError):return False
                wait_for(ready,"ChromeDriver ready")
                result=driver.request("POST","/session",{"capabilities":{"alwaysMatch":{
                    "browserName":"chrome","goog:chromeOptions":{"args":["--headless=new","--disable-background-networking","--disable-sync","--disable-extensions","--no-first-run","--no-default-browser-check",f"--user-data-dir={work/'profile'}"],"prefs":{"download.default_directory":str(downloads),"download.prompt_for_download":False,"download.directory_upgrade":True,"profile.default_content_setting_values.automatic_downloads":1}},
                    "goog:loggingPrefs":{"performance":"ALL","browser":"ALL"}
                }}})
                driver.session=result["sessionId"]
                print("Chromium version:",result["capabilities"]["browserVersion"],flush=True)
                check_page(driver,site,(site/"index.html").as_uri(),downloads,codes)
                origin=f"http://127.0.0.1:{server.server_port}"
                driver.cdp("Emulation.setDeviceMetricsOverride",{"width":390,"height":844,"deviceScaleFactor":1,"mobile":True})
                check_page(driver,site,origin+"/index.html",downloads,codes)
                assert driver.js("return document.documentElement.scrollWidth <= window.innerWidth+1"),"mobile horizontal overflow"
                # Test resource failure as well as a completely disabled script engine.
                driver.cdp("Network.enable",{})
                driver.cdp("Network.setCacheDisabled",{"cacheDisabled":True})
                driver.cdp("Network.setBlockedURLs",{"urls":["*standalone-data-5.js"]})
                driver.navigate(origin+"/index.html")
                assert driver.js("return document.querySelector('#fields').disabled")
                driver.cdp("Network.setBlockedURLs",{"urls":[]})
                driver.cdp("Emulation.setScriptExecutionDisabled",{"value":True})
                driver.navigate(origin+"/index.html")
                # Inspect the DOM without executing JavaScript in the disabled page.
                document=driver.cdp("DOM.getDocument",{"depth":1})["root"]["nodeId"]
                node=driver.cdp("DOM.querySelector",{"nodeId":document,"selector":"#fields"})["nodeId"]
                attributes=driver.cdp("DOM.getAttributes",{"nodeId":node})["attributes"]
                assert "disabled" in attributes[::2]
                driver.cdp("Emulation.setScriptExecutionDisabled",{"value":False})
                print("PASS Chromium mobile viewport and fail-closed form with scripts disabled",flush=True)
            finally:
                if driver.session:
                    with contextlib.suppress(Exception):driver.command("",method="DELETE")
                proc.terminate()
                try:proc.wait(timeout=5)
                except subprocess.TimeoutExpired:proc.kill();proc.wait()
                server.shutdown();server.server_close()
                if sys.exc_info()[0]:
                    log.seek(0);print(log.read()[-3000:],file=sys.stderr)
if __name__=="__main__":main()
