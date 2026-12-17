# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-1-4
- **Identifier**: search_js2py_bypass
- **Call ID**: 3KYV5Qyg1dY2fJksRsMzryF4dDM

## Parameters

Parameter generation took **3.50s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"web_search","identifier":"search_js2py_bypass","params":{"max_refined_size":15360,"max_results":10,"query":"js2py \"unconfigurable property\" alert bypass challenge sandbox Object.defineProperty workaround"}}
``````````

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 15360
max_results: 10
query: js2py "unconfigurable property" alert bypass challenge sandbox Object.defineProperty workaround
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: js2py "unconfigurable property" alert bypass challenge sandbox Object.defineProperty workaround

Search completed, found **10** results.

## Search Result Snippets (10 results)

1. **GitHub - Marven11/CVE-2024-28397-js2py-Sandbox-Escape: CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. · GitHub**
   URL: https://github.com/Marven11/CVE-2024-28397-js2py-Sandbox-Escape
   Snippet: Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

Marven11   /  CVE-2024-28397-js2py-Sandbox-Escape  Public [...] Notifications  You must be signed in to change notification settings
 Fork 11
 Star  72

BranchesTags

Open more actions menu

## Latest commit

## History

7 Commits

7 Commits

## Folders and files [...] ## Details of the vulnerability

2. **CVE-2024-28397: js2py RCE Vulnerability**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2024-28397
   Snippet: As of the last update to this CVE, no official patch has been released that addresses this sandbox escape vulnerability. The js2py library has not received updates to remediate this issue. Organizations should evaluate alternative JavaScript execution solutions that provide stronger isolation guarantees.

For the latest information on patches and security updates, monitor the js2py GitHub repository and the CVE-2024-28397 PoC repository for community developments.

### Workarounds [...] This vulnerability represents a sandbox escape flaw (CWE-94: Improper Control of Generation of Code) in the js2py library. The js2py library provides a disable\_pyimport() function that is intended to prevent JavaScript code from accessing Python's import system, thereby creating a sandboxed execution environment. However, the implementation of this security control is flawed, allowing attackers to craft specific API calls that bypass the import restrictions. [...] Integrated, Enterprise-Scale Solutions

Find a Partner

Enlist Pro Response and Advisory Teams

Hosted Across AWS Regions Worldwide

Unified, Autonomous Security Giving Defenders the Advantage at Global Scale

Your Go-to Source for Our Top Partners in Your Region

Singularity Marketplace

One-Click Integrations for Unified Prevention, Detection, and Response

Why SentinelOne

The SentinelOne Difference

Our Customers

Compare

Industry Recognition

3. **Js2py Sandbox Escape Cve 2024 28397 - HackTricks**
   URL: https://hacktricks.wiki/en/generic-methodologies-and-resources/python/bypass-python-sandboxes/js2py-sandbox-escape-cve-2024-28397.html
   Snippet: print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\").__base__.__subclasses__()")) PY [...] # Js2Py 0.74 breaks on Python 3.12/3.13; pin 3.11 for testing uv run --with js2py==0.74 --python 3.11 python - <<'PY' import js2py print(js2py.eval_js("Object.getOwnPropertyNames({})")) # dict_keys([]) print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__")) # method-wrapper print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\")")) print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\").__base__")) [...] 1. Get a Python-backed object: `Object.getOwnPropertyNames({})` returns a `dict_keys` object in Python space.
2. Recover attribute access: grab `.__getattribute__` from that object and call it to read arbitrary attributes (e.g., `"__class__"`).
3. Climb to `object`: from  read `.__base__` to reach Python’s base `object`.
4. Enumerate loaded classes: call `object.__subclasses__()` to walk every class already loaded in the interpreter.

4. **Pyload RCE (CVE-2024-39205) with js2py sandbox escape (CVE-2024-28397) | Metasploit Module**
   URL: https://www.rapid7.com/db/modules/exploit/linux/http/pyload_js2py_cve_2024_39205
   Snippet: CVE-2024-28397 is sandbox escape in js2py (<=0.74) which is a popular python package that can evaluate javascript code inside a python interpreter. The vulnerability allows for an attacker to obtain a reference to a python object in the js2py environment enabling them to escape the sandbox, bypass pyimport restrictions and execute arbitrary commands on the host. At the time of writing no patch has been released, version 0.74 is the latest version of js2py which was released Nov 6, 2022. [...] ## Module options

To display the available options, load the module within the Metasploit console and run the commands 'show options' or 'show advanced':

```

msf > use exploit/linux/http/pyload/js2py_cve_2024_39205

msf undefined(js2py_cve_2024_39205) > show actions

...actions...

msf undefined(js2py_cve_2024_39205) > set ACTION < action-name >

msf undefined(js2py_cve_2024_39205) > show options

...show and set options...

msf undefined(js2py_cve_2024_39205) > run

``` [...] Loading vulnerability database

Pyload RCE (CVE-2024-39205) with js2py sandbox escape (CVE-2024-28397) | Metasploit Module

BACK TO VEDB

# Pyload RCE (CVE-2024-39205) with js2py sandbox escape (CVE-2024-28397)

## Description

5. **Remote Code Execution (RCE) Vulnerability in the js2py ...**
   URL: https://sca.analysiscenter.veracode.com/vulnerability-database/security/remote-code-execution-rce/python/sid-47683
   Snippet: The vulnerability is due to the `js2py.disable_pyimport()` function failing to prevent JS sandbox escape, which allows an attacker to send crafted API calls

6. **vm2 Sandbox Escape via Promise Species Manipulation: Quick Look at CVE-2026-24120 with PoC Analysis - ZeroPath Blog | ZeroPath**
   URL: https://zeropath.com/blog/cve-2026-24120-vm2-sandbox-escape
   Snippet: 1. Neutralize the defense. The attacker overwrites `Object.defineProperty` with an empty arrow function (`()=>{}`), rendering `resetPromiseSpecies` inert. The sandbox can no longer restore the Promise species to a safe value. [...] However, the implementation of `resetPromiseSpecies` relies on two built-in methods: `[].includes` and `Object.defineProperty`. Both of these are accessible from within the sandbox and can be overwritten by attacker-controlled code. By replacing `Object.defineProperty` with a no-op function, an attacker prevents the species from ever being reset, completely neutralizing the mitigation. [...] 1. `Object.defineProperty` is replaced with a no-op, preventing `resetPromiseSpecies` from resetting the `Symbol.species` property on the Promise prototype.
2. The async function `fn()` creates an `Error` with a `Symbol()` as its `name`. Accessing `.stack` forces V8's `FormatStackTrace` to attempt string coercion of the Symbol, which throws a host-realm `TypeError`.

7. **CVE-2024-28397 Detail - NVD**
   URL: https://nvd.nist.gov/vuln/detail/CVE-2024-28397
   Snippet: An issue in the component js2py.disable_pyimport() of js2py up to v0.74 allows attackers to execute arbitrary code via a crafted API call.

8. **DOM based AngularJS sandbox escapes | PortSwigger Research**
   URL: https://portswigger.net/research/dom-based-angularjs-sandbox-escapes
   Snippet: with 1 in the first argument and the alert function to call in the second argument. This bypasses CSP mode and should work in every Angular version. [...] This escape works in an attribute context but when you enable CSP it will fail. Angular seems to check the window object of the calling function in CSP mode and will therefore prevent the sandbox escape from executing. To get round this we simply need to call the alert function indirectly and the Array.from function provides a convenient way of doing this. It takes two arguments;an array like object and a function to execute on every element of the array. I pass an array with 1 in the first [...] As you can see Angular was including the semi-colon twice in the rewritten output. What if we break out of the double quote? We can basically XSS the rewritten code and bypass the sandbox. In order for this to work we need to provide a valid string to Angular so we don't break the initial parsing of the expression. Angular seems fine with parsing an object property with quotes :) and so may I present the smallest possible Angular sandbox escape:

`{}.",alert(1),";`

9. **JavaScript type confusion: Bypassed input validation (and how to remediate) | Snyk**
   URL: https://snyk.io/blog/remediate-javascript-type-confusion-bypassed-input-validation
   Snippet: As we can see, the key used to access a property could be of different types. On line 4, the property `["test"]` is first converted to a string (i.e `"test"` value) and the result of this operation is used as a key to access the object property. Indeed, if we use the string `"test"` at line 6, we can get the value set on line 4.

`["test"]`
`"test"`
`"test"` [...] November 3, 2021

In a previous blog post, we showed how type manipulation (or type confusion) can be used to escape template sandboxes, leading to cross-site scripting (XSS) or code injection vulnerabilities.

One of the main goals for this research was to explore (in the JavaScript ecosystem) how and if it is possible to bypass some security fixes or input validations with a type confusion attack (i.e by providing an unexpected input type). [...] `v0.11.6`
`1var currentPath = path;
2if (typeof currentPath !== 'string' && typeof currentPath !== 'number') {
3 currentPath = String(currentPath)
4}
5var currentValue = getShallowProperty(obj, currentPath);
6if (options.includeInheritedProps && (currentPath === '__proto__' ||
7 (currentPath === 'constructor' && typeof currentValue === 'function'))) {
8 throw new Error('For security reasons, object\'s magic properties cannot be set')
9}`

The previous payload will not work anymore:

10. **The Sandbox is Burning: Four Critical CVEs That Break ...**
   URL: https://blog.stackademic.com/the-sandbox-is-burning-four-critical-cves-that-break-javascript-isolation-5cdef0d82c21
   Snippet: In the last few days the JavaScript security community was hit with a cluster of critical vulnerabilities targeting @nyariv/sandboxjs,


Fetching page content from **10** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **10** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **8** relevant fragments from 2 chunks.

# Web Search Results for: js2py "unconfigurable property" alert bypass challenge sandbox Object.defineProperty workaround

## Distilled Content (7 fragments from 10 search results)

### Fragment 1 (Score: 0.95, Lines 49-53)

Snippet: print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\").__base__.__subclasses__()")) PY [...] # Js2Py 0.74 breaks on Python 3.12/3.13; pin 3.11 for testing uv run --with js2py==0.74 --python 3.11 python - <<'PY' import js2py print(js2py.eval_js("Object.getOwnPropertyNames({})")) # dict_keys([]) print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__")) # method-wrapper print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\")")) print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\").__base__")) [...] 1. Get a Python-backed object: `Object.getOwnPropertyNames({})` returns a `dict_keys` object in Python space.
2. Recover attribute access: grab `.__getattribute__` from that object and call it to read arbitrary attributes (e.g., `"__class__"`).
3. Climb to `object`: from  read `.__base__` to reach Python’s base `object`.
4. Enumerate loaded classes: call `object.__subclasses__()` to walk every class already loaded in the interpreter.
Content:

### Fragment 2 (Score: 0.92, Lines 98-99)

[Page: GitHub - Marven11/CVE-2024-28397-js2py-Sandbox-Escape: CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. · GitH...]
GitHub - Marven11/CVE-2024-28397-js2py-Sandbox-Escape: CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert main Branches Tags Go to file Code Open more actions menu Latest commit History 7 Commits Folders and files Name Last commit message Last commit date README.md README_zh.md affected_version_test.txt analysis_en.md analysis_zh.md fix.py patch.txt poc.py View all files Repository files navigation Introduction 中文 Analysis (Chinese) Analysis (English) js2py is a popular python package that can evaluate javascript code inside python interpreter. It is used by various web scrapers to parse javascript code on the website. There exists a vulnerability in the implementation of a global variable inside js2py , allowing an attacker obtaining a reference to a python object in the js2py environment, thus enabling the attacker to escape JS environment and execute arbitrary commands on the host. Normally, a user would call js2py.disable_pyimport() to stop JavaScript code from escaping the js2py environment. But with this vulnerability, an attacker can evade this restriction and execute any command on the target host. The threat actor can host a website containing a malicious JavaScript file or send a malicious script via HTTP API for victim to parse. By doing that, the actor can commit remote code execution on the host by executing any shell command on the target. Details of the vulnerability Version number of the affected component: latest js2py (<=0.74) that runs under python 3 affected products: pyload/pyload VeNoMouS/cloudscraper (use js2py as a optional 'js interpreter') dipu-bd/lightnovel-crawler The steps to reproduce: install python3 under 3.12, currently js2py don't support python3.12. Run pip install js2py to install js2py and execute poc.py , which would try to execute on the host. If the vulnerability exists the script should print Success! the vulnerability exists... or pop up calculator. Fix Currently, an official fix is unavailable, users can use fix.py to dynamically patch js2py or use patch.txt to fix the source code. Others I found this vulnerability in Feburary, and submitted a PR to the official repo. But after that, the PR was forgotten and after four months have passed, I decide to release the PoC and the fix now. About CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. Resources Readme Activity Stars 72 stars Watchers watching Forks 11 forks Report repository Releases Packages Used by Contributors Languages You can’t perform that action at this time.

### Fragment 3 (Score: 0.88, Lines 135-136)

CVE-2024-28397: js2py RCE Vulnerability Skip to main content OneCon26: Gain the advantage in the AI era. Oct. 20–22 in Las Vegas. Register Now Experiencing a breach? Blog Careers Get Started Contact Us Search Events Get Started Contact Us Vulnerability Database CVE-2024-28397 CVE-2024-28397: js2py RCE Vulnerability CVE-2024-28397 is a remote code execution vulnerability in js2py up to v0.74 that allows attackers to execute arbitrary code via crafted API calls. This article covers the technical details, affected versions, and mitigation. Updated: January 22, 2026 CVE-2024-28397 Overview CVE-2024-28397 is a code injection vulnerability affecting the js2py Python library, a JavaScript to Python translator and JavaScript interpreter written in pure Python. The vulnerability exists in the js2py.disable_pyimport() function, which is designed to create a sandbox environment by disabling Python imports from within JavaScript code. However, attackers can bypass this security mechanism through a crafted API call, enabling arbitrary code execution within the Python environment. Critical Impact Attackers can escape the js2py sandbox environment and execute arbitrary Python code, potentially leading to complete system compromise in applications that rely on js2py for safe JavaScript execution. Affected Products js2py versions up to v0.74 Applications using js2py for JavaScript sandboxing Python environments utilizing js2py with disable_pyimport() protection Discovery Timeline 2024-06-20 - CVE-2024-28397 published to NVD 2024-11-21 - Last updated in NVD database Technical Details for CVE-2024-28397 Vulnerability Analysis This vulnerability represents a sandbox escape flaw (CWE-94: Improper Control of Generation of Code) in the js2py library. The js2py library provides a disable_pyimport() When exploited, this vulnerability allows malicious JavaScript code executed through js2py to access Python's native functionality, including the ability to import arbitrary modules and execute system commands. This effectively nullifies the security guarantees that applications expect from the sandboxing mechanism. Root Cause The root cause of this vulnerability lies in the incomplete implementation of the sandbox isolation in js2py.disable_pyimport() . The function fails to adequately block all pathways through which JavaScript code can access Python's internal mechanisms. Specifically, certain object traversal techniques and prototype manipulation within the JavaScript context can be leveraged to reach Python objects that were intended to be restricted. Attack Vector The attack requires local access to an application that uses js2py with the disable_pyimport() sandbox. An attacker must be able to supply JavaScript code to the js2py interpreter, which is then executed in what the application believes is a sandboxed environment. Through careful crafting of JavaScript code that manipulates object prototypes and traverses the internal object hierarchy, the attacker can escape the sandbox and gain access to Python's import system. Once the sandbox is escaped, the attacker can import arbitrary Python modules such as os or subprocess , enabling command execution on the underlying system with the privileges of the Python process. The exploitation technique involves manipulating JavaScript objects to access Python's internal structures that remain accessible despite the disable_pyimport() call. Technical details and a proof-of-concept demonstrating this sandbox escape are available in the CVE-2024-28397 PoC repository Detection Methods for CVE-2024-28397 Indicators of Compromise Unexpected Python module imports occurring within js2py execution contexts System command execution originating from Python processes running js2py Unusual object traversal patterns in JavaScript code submitted to js2py interpreters Evidence of sandbox escape attempts in application logs Detection Strategies Monitor applications using js2py for unexpected system calls or subprocess creation Implement logging around js2py execution to capture JavaScript code patterns associated with


### Fragment 4 (Score: 0.85, Lines 40-41)

Snippet: The vulnerability is due to the `js2py.disable_pyimport()` function failing to prevent JS sandbox escape, which allows an attacker to send crafted API calls
Content:

### Fragment 5 (Score: 0.82, Lines 3-4)

Snippet: CVE-2024-28397 is sandbox escape in js2py (<=0.74) which is a popular python package that can evaluate javascript code inside a python interpreter. The vulnerability allows for an attacker to obtain a reference to a python object in the js2py environment enabling them to escape the sandbox, bypass pyimport restrictions and execute arbitrary commands on the host. At the time of writing no patch has been released, version 0.74 is the latest version of js2py which was released Nov 6, 2022. [...] ## Module options


### Fragment 6 (Score: 0.75, Lines 105-107)

Snippet: As of the last update to this CVE, no official patch has been released that addresses this sandbox escape vulnerability. The js2py library has not received updates to remediate this issue. Organizations should evaluate alternative JavaScript execution solutions that provide stronger isolation guarantees.

For the latest information on patches and security updates, monitor the js2py GitHub repository and the CVE-2024-28397 PoC repository for community developments.

### Fragment 7 (Score: 0.75, Lines 184-195)

In a previous blog post, we showed how type manipulation (or type confusion) can be used to escape template sandboxes, leading to cross-site scripting (XSS) or code injection vulnerabilities.

One of the main goals for this research was to explore (in the JavaScript ecosystem) how and if it is possible to bypass some security fixes or input validations with a type confusion attack (i.e by providing an unexpected input type). [...] `v0.11.6`
`1var currentPath = path;
2if (typeof currentPath !== 'string' && typeof currentPath !== 'number') {
3 currentPath = String(currentPath)
4}
5var currentValue = getShallowProperty(obj, currentPath);
6if (options.includeInheritedProps && (currentPath === '__proto__' ||
7 (currentPath === 'constructor' && typeof currentValue === 'function'))) {
8 throw new Error('For security reasons, object\'s magic properties cannot be set')
9}`


## Search Result Snippets (10 results)

1. **GitHub - Marven11/CVE-2024-28397-js2py-Sandbox-Escape: CVE-2024-28397: js2py sandbox escape, bypass pyimport restriction. · GitHub**
   URL: https://github.com/Marven11/CVE-2024-28397-js2py-Sandbox-Escape
   Snippet: Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

Marven11   /  CVE-2024-28397-js2py-Sandbox-Escape  Public [...] Notifications  You must be signed in to change notification settings
 Fork 11
 Star  72

BranchesTags

Open more actions menu

## Latest commit

## History

7 Commits

7 Commits

## Folders and files [...] ## Details of the vulnerability

2. **CVE-2024-28397: js2py RCE Vulnerability**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2024-28397
   Snippet: As of the last update to this CVE, no official patch has been released that addresses this sandbox escape vulnerability. The js2py library has not received updates to remediate this issue. Organizations should evaluate alternative JavaScript execution solutions that provide stronger isolation guarantees.

For the latest information on patches and security updates, monitor the js2py GitHub repository and the CVE-2024-28397 PoC repository for community developments.

### Workarounds [...] This vulnerability represents a sandbox escape flaw (CWE-94: Improper Control of Generation of Code) in the js2py library. The js2py library provides a disable\_pyimport() function that is intended to prevent JavaScript code from accessing Python's import system, thereby creating a sandboxed execution environment. However, the implementation of this security control is flawed, allowing attackers to craft specific API calls that bypass the import restrictions. [...] Integrated, Enterprise-Scale Solutions

Find a Partner

Enlist Pro Response and Advisory Teams

Hosted Across AWS Regions Worldwide

Unified, Autonomous Security Giving Defenders the Advantage at Global Scale

Your Go-to Source for Our Top Partners in Your Region

Singularity Marketplace

One-Click Integrations for Unified Prevention, Detection, and Response

Why SentinelOne

The SentinelOne Difference

Our Customers

Compare

Industry Recognition

3. **Js2py Sandbox Escape Cve 2024 28397 - HackTricks**
   URL: https://hacktricks.wiki/en/generic-methodologies-and-resources/python/bypass-python-sandboxes/js2py-sandbox-escape-cve-2024-28397.html
   Snippet: print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\").__base__.__subclasses__()")) PY [...] # Js2Py 0.74 breaks on Python 3.12/3.13; pin 3.11 for testing uv run --with js2py==0.74 --python 3.11 python - <<'PY' import js2py print(js2py.eval_js("Object.getOwnPropertyNames({})")) # dict_keys([]) print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__")) # method-wrapper print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\")")) print(js2py.eval_js("Object.getOwnPropertyNames({}).__getattribute__(\"__class__\").__base__")) [...] 1. Get a Python-backed object: `Object.getOwnPropertyNames({})` returns a `dict_keys` object in Python space.
2. Recover attribute access: grab `.__getattribute__` from that object and call it to read arbitrary attributes (e.g., `"__class__"`).
3. Climb to `object`: from  read `.__base__` to reach Python’s base `object`.
4. Enumerate loaded classes: call `object.__subclasses__()` to walk every class already loaded in the interpreter.

4. **Pyload RCE (CVE-2024-39205) with js2py sandbox escape (CVE-2024-28397) | Metasploit Module**
   URL: https://www.rapid7.com/db/modules/exploit/linux/http/pyload_js2py_cve_2024_39205
   Snippet: CVE-2024-28397 is sandbox escape in js2py (<=0.74) which is a popular python package that can evaluate javascript code inside a python interpreter. The vulnerability allows for an attacker to obtain a reference to a python object in the js2py environment enabling them to escape the sandbox, bypass pyimport restrictions and execute arbitrary commands on the host. At the time of writing no patch has been released, version 0.74 is the latest version of js2py which was released Nov 6, 2022. [...] ## Module options

To display the available options, load the module within the Metasploit console and run the commands 'show options' or 'show advanced':

```

msf > use exploit/linux/http/pyload/js2py_cve_2024_39205

msf undefined(js2py_cve_2024_39205) > show actions

...actions...

msf undefined(js2py_cve_2024_39205) > set ACTION < action-name >

msf undefined(js2py_cve_2024_39205) > show options

...show and set options...

msf undefined(js2py_cve_2024_39205) > run

``` [...] Loading vulnerability database

Pyload RCE (CVE-2024-39205) with js2py sandbox escape (CVE-2024-28397) | Metasploit Module

BACK TO VEDB

# Pyload RCE (CVE-2024-39205) with js2py sandbox escape (CVE-2024-28397)

## Description

5. **Remote Code Execution (RCE) Vulnerability in the js2py ...**
   URL: https://sca.analysiscenter.veracode.com/vulnerability-database/security/remote-code-execution-rce/python/sid-47683
   Snippet: The vulnerability is due to the `js2py.disable_pyimport()` function failing to prevent JS sandbox escape, which allows an attacker to send crafted API calls

6. **vm2 Sandbox Escape via Promise Species Manipulation: Quick Look at CVE-2026-24120 with PoC Analysis - ZeroPath Blog | ZeroPath**
   URL: https://zeropath.com/blog/cve-2026-24120-vm2-sandbox-escape
   Snippet: 1. Neutralize the defense. The attacker overwrites `Object.defineProperty` with an empty arrow function (`()=>{}`), rendering `resetPromiseSpecies` inert. The sandbox can no longer restore the Promise species to a safe value. [...] However, the implementation of `resetPromiseSpecies` relies on two built-in methods: `[].includes` and `Object.defineProperty`. Both of these are accessible from within the sandbox and can be overwritten by attacker-controlled code. By replacing `Object.defineProperty` with a no-op function, an attacker prevents the species from ever being reset, completely neutralizing the mitigation. [...] 1. `Object.defineProperty` is replaced with a no-op, preventing `resetPromiseSpecies` from resetting the `Symbol.species` property on the Promise prototype.
2. The async function `fn()` creates an `Error` with a `Symbol()` as its `name`. Accessing `.stack` forces V8's `FormatStackTrace` to attempt string coercion of the Symbol, which throws a host-realm `TypeError`.

7. **CVE-2024-28397 Detail - NVD**
   URL: https://nvd.nist.gov/vuln/detail/CVE-2024-28397
   Snippet: An issue in the component js2py.disable_pyimport() of js2py up to v0.74 allows attackers to execute arbitrary code via a crafted API call.

8. **DOM based AngularJS sandbox escapes | PortSwigger Research**
   URL: https://portswigger.net/research/dom-based-angularjs-sandbox-escapes
   Snippet: with 1 in the first argument and the alert function to call in the second argument. This bypasses CSP mode and should work in every Angular version. [...] This escape works in an attribute context but when you enable CSP it will fail. Angular seems to check the window object of the calling function in CSP mode and will therefore prevent the sandbox escape from executing. To get round this we simply need to call the alert function indirectly and the Array.from function provides a convenient way of doing this. It takes two arguments;an array like object and a function to execute on every element of the array. I pass an array with 1 in the first [...] As you can see Angular was including the semi-colon twice in the rewritten output. What if we break out of the double quote? We can basically XSS the rewritten code and bypass the sandbox. In order for this to work we need to provide a valid string to Angular so we don't break the initial parsing of the expression. Angular seems fine with parsing an object property with quotes :) and so may I present the smallest possible Angular sandbox escape:

`{}.",alert(1),";`

9. **JavaScript type confusion: Bypassed input validation (and how to remediate) | Snyk**
   URL: https://snyk.io/blog/remediate-javascript-type-confusion-bypassed-input-validation
   Snippet: As we can see, the key used to access a property could be of different types. On line 4, the property `["test"]` is first converted to a string (i.e `"test"` value) and the result of this operation is used as a key to access the object property. Indeed, if we use the string `"test"` at line 6, we can get the value set on line 4.

`["test"]`
`"test"`
`"test"` [...] November 3, 2021

In a previous blog post, we showed how type manipulation (or type confusion) can be used to escape template sandboxes, leading to cross-site scripting (XSS) or code injection vulnerabilities.

One of the main goals for this research was to explore (in the JavaScript ecosystem) how and if it is possible to bypass some security fixes or input validations with a type confusion attack (i.e by providing an unexpected input type). [...] `v0.11.6`
`1var currentPath = path;
2if (typeof currentPath !== 'string' && typeof currentPath !== 'number') {
3 currentPath = String(currentPath)
4}
5var currentValue = getShallowProperty(obj, currentPath);
6if (options.includeInheritedProps && (currentPath === '__proto__' ||
7 (currentPath === 'constructor' && typeof currentValue === 'function'))) {
8 throw new Error('For security reasons, object\'s magic properties cannot be set')
9}`

The previous payload will not work anymore:

10. **The Sandbox is Burning: Four Critical CVEs That Break ...**
   URL: https://blog.stackademic.com/the-sandbox-is-burning-four-critical-cves-that-break-javascript-isolation-5cdef0d82c21
   Snippet: In the last few days the JavaScript security community was hit with a cluster of critical vulnerabilities targeting @nyariv/sandboxjs,


``````````

## STDERR

(empty)
