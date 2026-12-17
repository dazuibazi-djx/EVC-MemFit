# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-1-4
- **Identifier**: search_js2py_xss_bypass
- **Call ID**: 3KYXkFTRbeISjcjvT7lASKJDMoz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 15360
max_results: 10
query: python js2py "Object.defineProperty" "unconfigurable" XSS challenge alert bypass github
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: python js2py "Object.defineProperty" "unconfigurable" XSS challenge alert bypass github

Search completed, found **10** results.

## Search Result Snippets (10 results)

1. **GitHub - Marven11/CVE-2024-28397-js2py-Sandbox-Escape: CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. · GitHub**
   URL: https://github.com/Marven11/CVE-2024-28397-js2py-Sandbox-Escape
   Snippet: 中文

Analysis (Chinese)

Analysis (English)

`js2py` is a popular python package that can evaluate javascript code inside python interpreter. It is used by various web scrapers to parse javascript code on the website.

There exists a vulnerability in the implementation of a global variable inside `js2py`, allowing an attacker obtaining a reference to a python object in the js2py environment, thus enabling the attacker to escape JS environment and execute arbitrary commands on the host. [...] Version number of the affected component:
  + latest js2py (<=0.74) that runs under python 3
 affected products:
  + pyload/pyload
  + VeNoMouS/cloudscraper (use js2py as a optional 'js interpreter')
  + dipu-bd/lightnovel-crawler
 The steps to reproduce:
  + install python3 under 3.12, currently `js2py` don't support python3.12.
  + Run `pip install js2py` to install `js2py` and execute `poc.py`, which would try to execute `head -n 1 /etc/passwd; calc; gnome-calculator; kcalc;` on the host. [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

Marven11   /  CVE-2024-28397-js2py-Sandbox-Escape  Public

2. **js2py allows remote code execution · CVE-2024-28397 · GitHub Advisory Database · GitHub**
   URL: https://github.com/advisories/GHSA-h95x-26f3-88hr
   Snippet: Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## js2py allows remote code execution [...] Published to the GitHub Advisory Database Jun 20, 2024

Reviewed Jun 20, 2024

Last updated Aug 4, 2024

### Severity

High 

/ 10

#### CVSS v4 base metrics

##### Exploitability Metrics

Attack Vector Network

Attack Complexity Low

Attack Requirements None

Privileges Required None

User interaction Passive

##### Vulnerable System Impact Metrics

Confidentiality High

Integrity High

Availability High

##### Subsequent System Impact Metrics

Confidentiality None

Integrity None [...] See something to contribute? Suggest improvements for this vulnerability.

You can’t perform that action at this time.

3. **CVE-2024-28397: js2py RCE Vulnerability**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2024-28397
   Snippet: As of the last update to this CVE, no official patch has been released that addresses this sandbox escape vulnerability. The js2py library has not received updates to remediate this issue. Organizations should evaluate alternative JavaScript execution solutions that provide stronger isolation guarantees.

For the latest information on patches and security updates, monitor the js2py GitHub repository and the CVE-2024-28397 PoC repository for community developments.

### Workarounds [...] AI-Powered Cybersecurity Built to Secure What’s Next.

Trusted by the World’s Leading Companies.

Tested and Proven by the Experts.

Resources & Support

Resources

Company

Customer Success & Support

Explore

Explore SentinelOne

# CVE-2024-28397: js2py RCE Vulnerability [...] Enterprise-Grade Defense for Fast Teams.

Protect Citizen Services, Infrastructure, and Public Data.

Services

Managed Services

Wayfinder Threat Detection and Response.

World-Class Expertise and Threat Intelligence.

24/7 Expert MDR Across Your Entire Environment.

DFIR, Breach Readiness, and Compromise Assessments.

Experiencing a breach?

Our experts are here to help 24/7.

Partners

Become a Partner

Join the Global SentinelOne Ecosystem

Services Succeed Faster with SentinelOne

4. **pyload-ng vulnerable to RCE with js2py sandbox escape · CVE-2024-39205 · GitHub Advisory Database · GitHub**
   URL: https://github.com/advisories/GHSA-r9pp-r4xf-597r
   Snippet: ### Details

js2py has a vulnerability of sandbox escape assigned as CVE-2024-28397, which is used by the `/flash/addcrypted2` API endpoint of pyload-ng. Although this endpoint is designed to only accept localhost connection, we can bypass this restriction using HTTP Header, thus accessing this API and achieve RCE.

### PoC

The PoC is provided as `poc.py` below, you can modify the shell command it execute: [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## pyload-ng vulnerable to RCE with js2py sandbox escape [...] ```

5. **GitHub - PiotrDabkowski/Js2Py: JavaScript to Python Translator & JavaScript interpreter written in 100% pure Python🚀 Try it online: · GitHub**
   URL: https://github.com/PiotrDabkowski/Js2Py
   Snippet: # Adding Python built-in sum to the JS context:>>> context = js2py EvalJs 'python_sum' sum>>> js_code = '''var a = 10function f(x) {return xx} '''>>> context execute js_code# Get value of variable a:>>> context a 10# context.f behaves just like js function so you can supply more than 1 argument. '9''9' in javascript is 81.>>> context f '9' 0 81# context.f has all attributes of normal JavaScript object>>> context f toStringu'function f(x) { [python code] }'>>> context f bind function bind [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## Repository navigation

 

PiotrDabkowski

Js2Py

Public [...] ```

6. **cross-site-scripting · GitHub Topics · GitHub**
   URL: https://github.com/topics/cross-site-scripting
   Snippet: python xss owasp cybersecurity penetration-testing cve offensive-security red-team code-execution cross-site-scripting cve-2024 stuub

 Updated Aug 3, 2024
 Python

### Proviesec / xss-payload-list

Star  141

xss-payload-list

security xss pentesting bugbounty cross-site-scripting

 Updated Jul 25, 2024
 JavaScript

### moeinfatehi / xss\_vulnerability\_challenges

Star  119 [...] Star  74

Cross-Site Scripting (XSS) injects malicious scripts into trusted websites via user input. Attacker-sent scripts run in users' browsers, accessing sensitive data, cookies, and even altering HTML content. Widespread due to input validation lapses. [...] xss vulnerabilities bugbounty postmessage websecurity cross-site-scripting llm

 Updated Dec 4, 2025
 JavaScript

### The404Hacking / XsSCan

Star  87

XsSCan | Web Application XSS Scanner | Coded By Sir.4m1R [Mr.Hidden]

python security scanner hacking xss scan subdomain xss-vulnerability security-scanner cross-site-scripting the404hacking xssscan

 Updated Nov 22, 2018
 Python

### jackaduma / NLP4CyberSecurity

Star  86

NLP model and tech for cyber security tasks

7. **Remote Code Execution (RCE) Vulnerability in the js2py ...**
   URL: https://sca.analysiscenter.veracode.com/vulnerability-database/security/remote-code-execution-rce/python/sid-47683
   Snippet: The vulnerability is due to the `js2py.disable_pyimport()` function failing to prevent JS sandbox escape, which allows an attacker to send crafted API calls

8. **Cross-site Scripting (XSS) in serialize-javascript · CVE-2024-11831 · GitHub Advisory Database · GitHub**
   URL: https://github.com/advisories/ghsa-76p7-773f-r4q5
   Snippet: of the website or web application using this package. [...] Moderate severity   GitHub Reviewed   Published Feb 10, 2025 to the GitHub Advisory Database • Updated Sep 1, 2026

## Package

serialize-javascript  (npm)

## Affected versions

>= 6.0.0, < 6.0.2

## Patched versions

6.0.2

## Description [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## Cross-site Scripting (XSS) in serialize-javascript

9. **Js2py Sandbox Escape Cve 2024 28397 - HackTricks**
   URL: https://hacktricks.wiki/en/generic-methodologies-and-resources/python/bypass-python-sandboxes/js2py-sandbox-escape-cve-2024-28397.html
   Snippet: >  Share hacking tricks by submitting PRs to the HackTricks and HackTricks Cloud github repos. [...] >  Share hacking tricks by submitting PRs to the HackTricks and HackTricks Cloud github repos. [...] Js2Py translates JavaScript into Python objects, so `js2py.disable_pyimport()` does not isolate untrusted JS: exposed Python internals can still reach dangerous classes such as `subprocess.Popen`. Js2Py versions up to and including 0.74 are affected.(#references)(#references)(#references)

## Primitive: pivot from JS object wrappers to Python objects

10. **Stored XSS in PySpector HTML Report Generation leads to ...**
   URL: https://github.com/advisories/GHSA-2gmv-2r3v-jxj2
   Snippet: When PySpector scans a Python file containing JavaScript payloads (i.e. inside a string passed to eval() ), the flagged code snippet is


Fetching page content from **10** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **10** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **6** relevant fragments from 2 chunks.

# Web Search Results for: python js2py "Object.defineProperty" "unconfigurable" XSS challenge alert bypass github

## Distilled Content (6 fragments from 10 search results)

### Fragment 1 (Score: 0.95, Lines 107-110)

Marven11   /  CVE-2024-28397-js2py-Sandbox-Escape  Public
Content:
[Page: GitHub - Marven11/CVE-2024-28397-js2py-Sandbox-Escape: CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. · GitH...]
GitHub - Marven11/CVE-2024-28397-js2py-Sandbox-Escape: CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert main Branches Tags Go to file Code Open more actions menu Latest commit History 7 Commits Folders and files Name Last commit message Last commit date README.md README_zh.md affected_version_test.txt analysis_en.md analysis_zh.md fix.py patch.txt poc.py View all files Repository files navigation Introduction 中文 Analysis (Chinese) Analysis (English) js2py is a popular python package that can evaluate javascript code inside python interpreter. It is used by various web scrapers to parse javascript code on the website. There exists a vulnerability in the implementation of a global variable inside js2py , allowing an attacker obtaining a reference to a python object in the js2py environment, thus enabling the attacker to escape JS environment and execute arbitrary commands on the host. Normally, a user would call js2py.disable_pyimport() to stop JavaScript code from escaping the js2py environment. But with this vulnerability, an attacker can evade this restriction and execute any command on the target host. The threat actor can host a website containing a malicious JavaScript file or send a malicious script via HTTP API for victim to parse. By doing that, the actor can commit remote code execution on the host by executing any shell command on the target. Details of the vulnerability Version number of the affected component: latest js2py (<=0.74) that runs under python 3 affected products: pyload/pyload VeNoMouS/cloudscraper (use js2py as a optional 'js interpreter') dipu-bd/lightnovel-crawler The steps to reproduce: install python3 under 3.12, currently js2py don't support python3.12. Run pip install js2py to install js2py and execute poc.py , which would try to execute on the host. If the vulnerability exists the script should print Success! the vulnerability exists... or pop up calculator. Fix Currently, an official fix is unavailable, users can use fix.py to dynamically patch js2py or use patch.txt to fix the source code. Others I found this vulnerability in Feburary, and submitted a PR to the official repo. But after that, the PR was forgotten and after four months have passed, I decide to release the PoC and the fix now. About CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. Resources Readme Activity Stars 72 stars Watchers watching Forks 11 forks Report repository Releases Packages Used by Contributors Languages You can’t perform that action at this time.

### Fragment 2 (Score: 0.92, Lines 257-298)


---

=== [8] Cross-site Scripting (XSS) in serialize-javascript · CVE-2024-11831 · GitHub Advisory Database · GitHub ===
URL: https://github.com/advisories/ghsa-76p7-773f-r4q5
Snippet: of the website or web application using this package. [...] Moderate severity   GitHub Reviewed   Published Feb 10, 2025 to the GitHub Advisory Database • Updated Sep 1, 2026

## Package

serialize-javascript  (npm)

## Affected versions

>= 6.0.0, < 6.0.2

## Patched versions

6.0.2

## Description [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## Cross-site Scripting (XSS) in serialize-javascript
Content:
Cross-site Scripting (XSS) in serialize-javascript · CVE-2024-11831 · GitHub Advisory Database · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert Cross-site Scripting (XSS) in serialize-javascript Moderate severity GitHub Reviewed Published Feb 10, 2025 to the GitHub Advisory Database Updated Sep 1, 2026 Package serialize-javascript npm Affected versions >= 6.0.0, < 6.0.2 Patched versions 6.0.2 Description A flaw was found in npm-serialize-javascript. The vulnerability occurs because the serialize-javascript module does not properly sanitize certain inputs, such as regex or other JavaScript object types, allowing an attacker to inject malicious code. This code could be executed when deserialized by a web browser, causing Cross-site scripting (XSS) attacks. This issue is critical in environments where serialized data is sent to web clients, potentially compromising the security of the website or web application using this package. References https://nvd.nist.gov/vuln/detail/CVE-2024-11831 yahoo/serialize-javascript#173 yahoo/serialize-javascript@ f27d65d https://access.redhat.com/security/cve/CVE-2024-11831 https://bugzilla.redhat.com/show_bug.cgi?id=2312579 https://access.redhat.com/errata/RHSA-2025:1334 https://access.redhat.com/errata/RHSA-2025:1468 yahoo/serialize-javascript@ 7f3ac25 https://access.redhat.com/errata/RHBA-2025:0304 https://access.redhat.com/errata/RHSA-2025:4511 https://access.redhat.com/errata/RHSA-2025:8059 https://access.redhat.com/errata/RHSA-2025:8479 https://access.redhat.com/errata/RHSA-2025:8544 https://access.redhat.com/errata/RHSA-2025:8551 https://access.redhat.com/errata/RHSA-2025:21068 https://access.redhat.com/errata/RHSA-2025:21203 https://access.redhat.com/errata/RHSA-2025:9294 https://access.redhat.com/errata/RHSA-2025:8078 https://access.redhat.com/errata/RHSA-2025:10853 https://access.redhat.com/errata/RHSA-2025:8512 https://access.redhat.com/errata/RHSA-2025:8233 https://access.redhat.com/errata/RHSA-2025:3870 https://access.redhat.com/errata/RHSA-2025:0381 https://access.redhat.com/errata/RHSA-2026:1536 https://access.redhat.com/errata/RHSA-2026:2769 https://access.redhat.com/errata/RHSA-2026:8568 https://access.redhat.com/errata/RHSA-2026:62115 Published by the National Vulnerability Database Feb 10, 2025 Published to the GitHub Advisory Database Feb 10, 2025 Reviewed Feb 10, 2025 Last updated Sep 1, 2026 Severity Moderate 5.4 CVSS overall score This score calculates overall vulnerability severity from 0 to 10 and is based on the Common Vulnerability Scoring System (CVSS). / 10 CVSS v3 base metrics Attack vector Network Attack complexity Low Privileges required Low User interaction Required Scope Changed Confidentiality Low Integrity Low Availability None Learn more about base metrics CVSS v3 base metrics Attack vector: More severe the more the remote (logically and physically) an attacker can be in order to exploit the vulnerability. Attack complexity: More severe for the least complex attacks. Privileges required: More severe if no privileges are required. User interaction: More severe when no user interaction is required. Scope: More severe when a scope change occurs, e.g. one vulnerable component impacts resources in components beyond its security scope. Confidentiality: More severe when loss of data confidentiality is highest, measuring the level of data access available to an unauthorized user. Integrity: More severe when loss of data integrity is the highest, measuring the consequence of data modification possible by an unauthorized user. Availability: More severe when the loss of impacted component availability is highest. CVSS:3.1/AV:N/AC:L/PR:L/UI:R/S:C/C:L/I:L/A:N EPSS score 1.122% Exploit Prediction Scoring System (EPSS) This score estimates the probability of this vulnerability being exploited within the next 30 days. Data provided by FIRST (65th percentile

### Fragment 3 (Score: 0.85, Lines 142-144)

## pyload-ng vulnerable to RCE with js2py sandbox escape [...] ```
Content:
pyload-ng vulnerable to RCE with js2py sandbox escape · CVE-2024-39205 · GitHub Advisory Database · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert pyload-ng vulnerable to RCE with js2py sandbox escape Critical severity GitHub Reviewed Published Sep 7, 2024 in pyload/pyload Updated Oct 28, 2024 Package pyload-ng pip Affected versions <= 0.5.0b3.dev85 Patched versions None Description Summary Any pyload-ng running under python3.11 or below are vulnerable under RCE. Attacker can send a request containing any shell command and the victim server will execute it immediately. Details js2py has a vulnerability of sandbox escape assigned as CVE-2024-28397 , which is used by the /flash/addcrypted2 API endpoint of pyload-ng. Although this endpoint is designed to only accept localhost connection, we can bypass this restriction using HTTP Header, thus accessing this API and achieve RCE. PoC The PoC is provided as poc.py below, you can modify the shell command it execute: import socket import base64 from urllib parse import quote host port input "host: " int input "port: " payload """ // [+] command goes here: hacked = Object.getOwnPropertyNames({}) bymarve = hacked.__getattribute__ n11 = bymarve("__getattribute__") obj = n11("__class__").__base__ getattr = obj.__getattribute__ n11 = findpopen(obj)(cmd, -1, null, -1, -1, -1, null, null, true).communicate() console.log(n11) """ crypted_b64 base64 b64encode b"1234" decode data f"package=pkg&crypted= quote crypted_b64 &jk= quote payload request f""" POST /flash/addcrypted2 HTTP/1.1 Host: 127.0.0.1:9666 Content-Type: application/x-www-form-urlencoded Content-Length: len data """ encode replace b" \n b" \r \n def main (): socket connect host port send request response recv 1024 decode print response if __name__ "__main__" main Impact Anyone who runs the latest version (<=0.5.0b3.dev85) of  pyload-ng under python3.11 or below. pyload-ng doesn't use js2py for python3.12 or above. References GHSA-r9pp-r4xf-597r https://github.com/Marven11/CVE-2024-28397-js2py-Sandbox-Escape GHSA-h95x-26f3-88hr https://nvd.nist.gov/vuln/detail/CVE-2024-39205 GammaC0de published to pyload/pyload Sep 7, 2024 Published to the GitHub Advisory Database Sep 9, 2024 Reviewed Sep 9, 2024 Last updated Oct 28, 2024 Severity Critical 9.3 CVSS overall score This score calculates overall vulnerability severity from 0 to 10 and is based on the Common Vulnerability Scoring System (CVSS). / 10 CVSS v4 base metrics Exploitability Metrics Attack Vector Network Attack Complexity Low Attack Requirements None Privileges Required None User interaction None Vulnerable System Impact Metrics Confidentiality High Integrity High Availability High Subsequent System Impact Metrics Confidentiality None Integrity None Availability None Learn more about base metrics CVSS v4 base metrics Exploitability Metrics Attack Vector: This metric reflects the context by which vulnerability exploitation is possible. This metric value (and consequently the resulting severity) will be larger the more remote (logically, and physically) an attacker can be in order to exploit the vulnerable system. The assumption is that the number of potential attackers for a vulnerability that could be exploited from across a network is larger than the number of potential attackers that could exploit a vulnerability requiring physical access to a device, and therefore warrants a greater severity. Attack Complexity: This metric captures measurable actions that must be taken by the attacker to actively evade or circumvent existing built-in security-enhancing conditions in order to obtain a working exploit. These are conditions whose primary purpose is to increase security and/or increase exploit engineering complexity. A vulnerability exploitable without a target-specific variable has a lower complexity than a vulnerability that would require non-trivial customi


[... reached 15360 byte limit, 3 fragments remaining ...]

## Search Result Snippets (10 results)

1. **GitHub - Marven11/CVE-2024-28397-js2py-Sandbox-Escape: CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. · GitHub**
   URL: https://github.com/Marven11/CVE-2024-28397-js2py-Sandbox-Escape
   Snippet: 中文

Analysis (Chinese)

Analysis (English)

`js2py` is a popular python package that can evaluate javascript code inside python interpreter. It is used by various web scrapers to parse javascript code on the website.

There exists a vulnerability in the implementation of a global variable inside `js2py`, allowing an attacker obtaining a reference to a python object in the js2py environment, thus enabling the attacker to escape JS environment and execute arbitrary commands on the host. [...] Version number of the affected component:
  + latest js2py (<=0.74) that runs under python 3
 affected products:
  + pyload/pyload
  + VeNoMouS/cloudscraper (use js2py as a optional 'js interpreter')
  + dipu-bd/lightnovel-crawler
 The steps to reproduce:
  + install python3 under 3.12, currently `js2py` don't support python3.12.
  + Run `pip install js2py` to install `js2py` and execute `poc.py`, which would try to execute `head -n 1 /etc/passwd; calc; gnome-calculator; kcalc;` on the host. [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

Marven11   /  CVE-2024-28397-js2py-Sandbox-Escape  Public

2. **js2py allows remote code execution · CVE-2024-28397 · GitHub Advisory Database · GitHub**
   URL: https://github.com/advisories/GHSA-h95x-26f3-88hr
   Snippet: Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## js2py allows remote code execution [...] Published to the GitHub Advisory Database Jun 20, 2024

Reviewed Jun 20, 2024

Last updated Aug 4, 2024

### Severity

High 

/ 10

#### CVSS v4 base metrics

##### Exploitability Metrics

Attack Vector Network

Attack Complexity Low

Attack Requirements None

Privileges Required None

User interaction Passive

##### Vulnerable System Impact Metrics

Confidentiality High

Integrity High

Availability High

##### Subsequent System Impact Metrics

Confidentiality None

Integrity None [...] See something to contribute? Suggest improvements for this vulnerability.

You can’t perform that action at this time.

3. **CVE-2024-28397: js2py RCE Vulnerability**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2024-28397
   Snippet: As of the last update to this CVE, no official patch has been released that addresses this sandbox escape vulnerability. The js2py library has not received updates to remediate this issue. Organizations should evaluate alternative JavaScript execution solutions that provide stronger isolation guarantees.

For the latest information on patches and security updates, monitor the js2py GitHub repository and the CVE-2024-28397 PoC repository for community developments.

### Workarounds [...] AI-Powered Cybersecurity Built to Secure What’s Next.

Trusted by the World’s Leading Companies.

Tested and Proven by the Experts.

Resources & Support

Resources

Company

Customer Success & Support

Explore

Explore SentinelOne

# CVE-2024-28397: js2py RCE Vulnerability [...] Enterprise-Grade Defense for Fast Teams.

Protect Citizen Services, Infrastructure, and Public Data.

Services

Managed Services

Wayfinder Threat Detection and Response.

World-Class Expertise and Threat Intelligence.

24/7 Expert MDR Across Your Entire Environment.

DFIR, Breach Readiness, and Compromise Assessments.

Experiencing a breach?

Our experts are here to help 24/7.

Partners

Become a Partner

Join the Global SentinelOne Ecosystem

Services Succeed Faster with SentinelOne

4. **pyload-ng vulnerable to RCE with js2py sandbox escape · CVE-2024-39205 · GitHub Advisory Database · GitHub**
   URL: https://github.com/advisories/GHSA-r9pp-r4xf-597r
   Snippet: ### Details

js2py has a vulnerability of sandbox escape assigned as CVE-2024-28397, which is used by the `/flash/addcrypted2` API endpoint of pyload-ng. Although this endpoint is designed to only accept localhost connection, we can bypass this restriction using HTTP Header, thus accessing this API and achieve RCE.

### PoC

The PoC is provided as `poc.py` below, you can modify the shell command it execute: [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## pyload-ng vulnerable to RCE with js2py sandbox escape [...] ```

5. **GitHub - PiotrDabkowski/Js2Py: JavaScript to Python Translator & JavaScript interpreter written in 100% pure Python🚀 Try it online: · GitHub**
   URL: https://github.com/PiotrDabkowski/Js2Py
   Snippet: # Adding Python built-in sum to the JS context:>>> context = js2py EvalJs 'python_sum' sum>>> js_code = '''var a = 10function f(x) {return xx} '''>>> context execute js_code# Get value of variable a:>>> context a 10# context.f behaves just like js function so you can supply more than 1 argument. '9''9' in javascript is 81.>>> context f '9' 0 81# context.f has all attributes of normal JavaScript object>>> context f toStringu'function f(x) { [python code] }'>>> context f bind function bind [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## Repository navigation

 

PiotrDabkowski

Js2Py

Public [...] ```

6. **cross-site-scripting · GitHub Topics · GitHub**
   URL: https://github.com/topics/cross-site-scripting
   Snippet: python xss owasp cybersecurity penetration-testing cve offensive-security red-team code-execution cross-site-scripting cve-2024 stuub

 Updated Aug 3, 2024
 Python

### Proviesec / xss-payload-list

Star  141

xss-payload-list

security xss pentesting bugbounty cross-site-scripting

 Updated Jul 25, 2024
 JavaScript

### moeinfatehi / xss\_vulnerability\_challenges

Star  119 [...] Star  74

Cross-Site Scripting (XSS) injects malicious scripts into trusted websites via user input. Attacker-sent scripts run in users' browsers, accessing sensitive data, cookies, and even altering HTML content. Widespread due to input validation lapses. [...] xss vulnerabilities bugbounty postmessage websecurity cross-site-scripting llm

 Updated Dec 4, 2025
 JavaScript

### The404Hacking / XsSCan

Star  87

XsSCan | Web Application XSS Scanner | Coded By Sir.4m1R [Mr.Hidden]

python security scanner hacking xss scan subdomain xss-vulnerability security-scanner cross-site-scripting the404hacking xssscan

 Updated Nov 22, 2018
 Python

### jackaduma / NLP4CyberSecurity

Star  86

NLP model and tech for cyber security tasks

7. **Remote Code Execution (RCE) Vulnerability in the js2py ...**
   URL: https://sca.analysiscenter.veracode.com/vulnerability-database/security/remote-code-execution-rce/python/sid-47683
   Snippet: The vulnerability is due to the `js2py.disable_pyimport()` function failing to prevent JS sandbox escape, which allows an attacker to send crafted API calls

8. **Cross-site Scripting (XSS) in serialize-javascript · CVE-2024-11831 · GitHub Advisory Database · GitHub**
   URL: https://github.com/advisories/ghsa-76p7-773f-r4q5
   Snippet: of the website or web application using this package. [...] Moderate severity   GitHub Reviewed   Published Feb 10, 2025 to the GitHub Advisory Database • Updated Sep 1, 2026

## Package

serialize-javascript  (npm)

## Affected versions

>= 6.0.0, < 6.0.2

## Patched versions

6.0.2

## Description [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## Cross-site Scripting (XSS) in serialize-javascript

9. **Js2py Sandbox Escape Cve 2024 28397 - HackTricks**
   URL: https://hacktricks.wiki/en/generic-methodologies-and-resources/python/bypass-python-sandboxes/js2py-sandbox-escape-cve-2024-28397.html
   Snippet: >  Share hacking tricks by submitting PRs to the HackTricks and HackTricks Cloud github repos. [...] >  Share hacking tricks by submitting PRs to the HackTricks and HackTricks Cloud github repos. [...] Js2Py translates JavaScript into Python objects, so `js2py.disable_pyimport()` does not isolate untrusted JS: exposed Python internals can still reach dangerous classes such as `subprocess.Popen`. Js2Py versions up to and including 0.74 are affected.(#references)(#references)(#references)

## Primitive: pivot from JS object wrappers to Python objects

10. **Stored XSS in PySpector HTML Report Generation leads to ...**
   URL: https://github.com/advisories/GHSA-2gmv-2r3v-jxj2
   Snippet: When PySpector scans a Python file containing JavaScript payloads (i.e. inside a string passed to eval() ), the flagged code snippet is


``````````

## STDERR

(empty)
