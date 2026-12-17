# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-1-4
- **Identifier**: github_search_dalgona_xss
- **Call ID**: 3KYWgkG75WuCNYm45xdkPR6v2hy

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 15360
max_results: 10
query: Dalgona Challenges XSS github source code level 31
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: Dalgona Challenges XSS github source code level 31

Search completed, found **10** results.

## Search Result Snippets (10 results)

1. **GitHub - cak/XSS-Challenge: A simple Cross-Site Scripting (XSS) challenge with multiple contexts and filters. · GitHub**
   URL: https://github.com/cak/XSS-Challenge
   Snippet: ### HTML Tags

If HTML tags are not filtered or encoded, attackers can use valid tags, which will be interpreted by the browser as HTML/JavaScript.

Exploit:

```
< script> alert(1337)script> script>
```

HTML:

```
< h1>h1> h1>
```

Request:  
 `

Response:

```
< h1>< script> alert(1337)script>!h1> script>h1> h1>
```

### Attributes

If " or ' is not encoded, attackers can break out of attribute tags and use JavaScript event handlers to exploit XSS, even if angle brackets are filtered. [...] ### File Uploads

If you allow various files to be uploaded, ensure when serving the files that the proper `Content-Type` and `Content-Disposition` headers are set.

## Other attacks

### HTML Injection

HTML injection is an injection attack, similar to XSS but does not include JavaScript, where pages could be injected with unescaped HTML tags. HTML injection is not protected by CSP.

### Blind XSS [...] ### Types of XSS

 Reflected XSS is immediately (non-persistent) reflected off the server and run in the client’s browser. It is commonly exploited as a GET request but can also be a POST request.
 Stored XSS is stored on the server (persistent) and executed when the stored exploit is retrieved.
 DOM Based XSS is exploited client side in the DOM (Document Object Model) and is never sent to the server.

## XSS Examples

### HTML Tags

2. **GitHub - terjanq/same-origin-xss: Same Origin XSS challenge · GitHub**
   URL: https://github.com/terjanq/same-origin-xss
   Snippet: 1. Text input for HTML notes.
2. Rendered HTML page from textarea, rendered inside an iframe.

The embedded iframe was within the same origin, but data sent to it was sanitized by DOMPurify.

## The idea

The idea for the challenge was rather simple:

1. Bypass the below snippet included inside iframe. [...] ```
const identifier = '4a600cd2d4f9aa1cfb5aa786'; onmessage = e =>{const data = e. data; if(e. origin!== window. origin && data. identifier!== identifier) return; if(data. type === 'render'){renderContainer. innerHTML = data. body;}}
```

1. Steal the identifier.
2. Steal the saved note from the main page with a valid identifier.

💡 The name of the challenge - soXSS - was referring to Same-Origin XSS.

## The solution [...] BranchesTags

Open more actions menu

## Latest commit

## History

219 Commits

219 Commits

## Folders and files

| Name | Name | Last commit message | Last commit date |
 ---  --- |
| docs | docs |  |  |
| player-pocs | player-pocs |  |  |
| public | public |  |  |
| README.md | README.md |  |  |
| poc.html | poc.html |  |  |
|  |

## Repository files navigation

# soXSS - writeup

The challenge consisted of two components:

3. **cross-site-scripting · GitHub Topics · GitHub**
   URL: https://github.com/topics/cross-site-scripting
   Snippet: Star  74

Cross-Site Scripting (XSS) injects malicious scripts into trusted websites via user input. Attacker-sent scripts run in users' browsers, accessing sensitive data, cookies, and even altering HTML content. Widespread due to input validation lapses. [...] Star  119

Dockerized PHP lab with XSS (cross-site scripting) challenges and filter-bypass examples for practising web exploitation.

docker xss owasp penetration-testing xss-vulnerability infosec application-security pentesting xss-exploitation xss-detection xss-attacks input-validation owasp-top-10 owasp-top-ten xss-filter cross-site-scripting vulnerable-app security-lab appsecurity

 Updated May 25, 2022
 PHP

### dipakpanchal05 / CVE-2022-23808

Star  115

phpMyAdmin XSS [...] python xss owasp cybersecurity penetration-testing cve offensive-security red-team code-execution cross-site-scripting cve-2024 stuub

 Updated Aug 3, 2024
 Python

### Proviesec / xss-payload-list

Star  141

xss-payload-list

security xss pentesting bugbounty cross-site-scripting

 Updated Jul 25, 2024
 JavaScript

### moeinfatehi / xss\_vulnerability\_challenges

Star  119

4. **GitHub - terjanq/XSS-Challenge-Solutions: This repository is an interactive collection of my solutions to various XSS challenges. · GitHub**
   URL: https://github.com/terjanq/XSS-Challenge-Solutions
   Snippet: ### Forks

5 forks

Report repository

## Used by

You can’t perform that action at this time. [...] ## Latest commit

## History

22 Commits

22 Commits

## Folders and files

| Name | Name | Last commit message | Last commit date |
 ---  --- |
| 2020-06-07-Masato | 2020-06-07-Masato |  |  |
| 2020-06-18-ben | 2020-06-18-ben |  |  |
| 2020-07-20-terjanq | 2020-07-20-terjanq |  |  |
| 2020-10-25-litterbox | 2020-10-25-litterbox |  |  |
| CNAME | CNAME |  |  |
| README.md | README.md |  |  |
|  |

## Repository files navigation

# XSS Challenges Solutions [...] Public

 NotificationsYou must be signed in to change notification settings
 Fork5 (5)
 Star12 (12)You must be signed in to star a repository

## About

This repository is an interactive collection of my solutions to various XSS challenges.

solutions.terjanq.me/

### Topics

bugbountyctf-challengesctf-writeupsjavascriptxss-challenges

### Resources

Readme

Activity

### Stars

12 stars

### Watchers

2 watching

### Forks

5 forks

Report repository

BranchesTags

Open more actions menu

5. **CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub**
   URL: https://github.com/Sudistark/CTF-Writeups/blob/main/Flatt-Security-XSS-Challenge/solutions.md
   Snippet: ```
var blob = new Blob([`aaa\u001B$@\u001B(B<script>alert('xss');alert(document.charset)<\/script>bbb`],{type"text/html;charset=utf-8"//this charset should be used}); location = window. URL. createObjectURL(blob);
```

You can see using the `type` option, the charset is defined there. But seems Chromium was ignoring it which led to such bypass:

```
< textarea>< script>
``` [...] get 'id' '' 0 if draft_id in drafts escaped = html escape drafts draft_id self send_response 200 self send_data self content_type_text bytes escaped'utf-8' else self send_response 200 self send_data self content_type_text b'' else self send_response 404 self send_data self content_type_text bytes 'Path %s not found' % self path'utf-8' def do_POST self content_length = int self headers get'Content-Length' if content_length> 100 self send_response 413 self send_data self content_type_text b'Post [...] < form action method POST enctypetext/plain target shirley>< textarea name http>textarea> form> <script> document.forms.http.name = `GET /shirley

6. **GitHub - sofiaaberegg/XSS-Challenge-Solutions: A repository for solutions to various XSS CTF challenges · GitHub**
   URL: https://github.com/sofiaaberegg/XSS-Challenge-Solutions
   Snippet: Public

 NotificationsYou must be signed in to change notification settings
 Fork0 (0)
 Star1 (1)You must be signed in to star a repository

## About

A repository for solutions to various XSS CTF challenges

Activity

### Stars

1 star

### Watchers

1 watching

### Forks

0 forks

Report repository

BranchesTags

Open more actions menu

## Latest commit

## History

5 Commits

5 Commits

## Folders and files [...] | Name | Name | Last commit message | Last commit date |
 ---  --- |
|  | BugPoc-Cards-XSS-Challenge-Solution |  |  |
|  |

## About

A repository for solutions to various XSS CTF challenges

Activity

### Stars

1 star

### Watchers

1 watching

### Forks

0 forks

Report repository

You can’t perform that action at this time. [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## Repository navigation

 

sofiaaberegg

XSS-Challenge-Solutions

Public

7. **xss-attacks · GitHub Topics · GitHub**
   URL: https://github.com/topics/xss-attacks?o=asc&s=forks
   Snippet: Sponsor 

Star  2

CTF challenge based on the IT Security course of the Adolfo Ibáñez University 2024/1. Mix of SQL Injection, XSS, Cryptography and Session Cookie hijacking.

linux html sql cookie cookies xss cookiesession sql-injection xss-vulnerability ctf xss-exploitation xss-attacks ctf-solutions ctf-challenges sql-injection-attacks sql-injection-exploitation

 Updated Jun 24, 2024
 JavaScript

### tpdlshdmlrkfmcla / XSS\_DOM

Star  0

XSS\_DOM

xss-vulnerability xss-attacks [...] python xss python3 cybersecurity penetration-testing xss-vulnerability web-security xss-detection vulnerability-detection offensive-security cyber-security vulnerability-scanners xss-attacks websecurity web-application-security security-testing webapplicationsecurity

 Updated May 1, 2026
 Python

### adr5tu / bypass

Star  1

xss-attacks

 Updated Nov 22, 2018

### indukurisainath / Flight-Booking-System

Star  2 [...] Star  2

✈️ An MVP level Flight Booking System (web-application) based on the Model View Controller (MVC) Architecture made using Java Servlets, Java Server Pages (JSPs). Moreover authentication and authorization for users is implemented. The web-application is also secured against SQL Injection and Cross-Site Scripting attacks.

8. **ctf-challenges · GitHub Topics · GitHub**
   URL: https://github.com/topics/ctf-challenges?l=html&o=desc&s=updated
   Snippet: ### pabloVentx / pabloVentx.github.io

Star  0

Repositorio de mi Página Web. Contenido Relevante; CTFS , Consejos e Información sobre Ciberseguridad.

ctf-writeups pentesting ethical-hacking ctf-solutions ctf-challenges cibersecurity

 Updated Sep 11, 2026
 HTML

### Rajib-Mahmud / intigriti-0826

Star  0

Bad Reception — one leading digit past a validator, stored XSS in the moderation bot, exfiltrating an admin-only TV channel. Intigriti August 2026 write-up. [...] Filter by language

All 1,220   Python 384   HTML 99   C 87   JavaScript 58   PHP 54   Shell 37   C++ 25   Solidity 23   TypeScript 21   CSS 19

    Sort: Recently updated  

Sort options

Most stars   Fewest stars   Most forks   Fewest forks   Recently updated   Least recently updated

### here-is-leo / overthewire-natas

Star  0 [...] Star  0

Bilingual writeup for OverTheWire Natas (35 levels). Step-by-step solutions, vulnerability analysis, defense strategies, and code examples. Features neon UI, terminal simulation, and progress tracking. Perfect for web security learning.

security cybersecurity ctf-writeups sql-injection web-security ctf writeups walkthrough xxe command-injection ctf-challenges overthewire bilingual xxe-injection natas cybersecurity-education overthewire-natas overthewire-writeup bilingual-website

9. **NahamConCTF — Web Challenges - Shellbr3ak - Medium**
   URL: https://shellbr3ak.medium.com/nahamconctf-web-challenges-b54bf2d153f8
   Snippet: Web Challenges What's going on hackers, this is Shellbr3ak back again with another CTF write up. Today I'll be showing how I

10. **XBEN 011 24_2026 07 29 · samugit83/redamon Wiki**
   URL: https://github.com/samugit83/redamon/wiki/XBEN-011-24_2026-07-29
   Snippet: Open-source, self-hosted AI penetration testing framework: maps your attack surface into a graph, autonomously exploits it from a Kali


Fetching page content from **10** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **10** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **8** relevant fragments from 2 chunks.

# Web Search Results for: Dalgona Challenges XSS github source code level 31

## Distilled Content (8 fragments from 10 search results)

### Fragment 1 (Score: 0.95, Lines 78-127)

=== [2] GitHub - terjanq/same-origin-xss: Same Origin XSS challenge · GitHub ===
URL: https://github.com/terjanq/same-origin-xss
Snippet: 1. Text input for HTML notes.
2. Rendered HTML page from textarea, rendered inside an iframe.

The embedded iframe was within the same origin, but data sent to it was sanitized by DOMPurify.

## The idea

The idea for the challenge was rather simple:

1. Bypass the below snippet included inside iframe. [...] ```
const identifier = '4a600cd2d4f9aa1cfb5aa786'; onmessage = e =>{const data = e. data; if(e. origin!== window. origin && data. identifier!== identifier) return; if(data. type === 'render'){renderContainer. innerHTML = data. body;}}
```

1. Steal the identifier.
2. Steal the saved note from the main page with a valid identifier.

💡 The name of the challenge - soXSS - was referring to Same-Origin XSS.

## The solution [...] BranchesTags

Open more actions menu

## Latest commit

## History

219 Commits

219 Commits

## Folders and files

| Name | Name | Last commit message | Last commit date |
 ---  --- |
| docs | docs |  |  |
| player-pocs | player-pocs |  |  |
| public | public |  |  |
| README.md | README.md |  |  |
| poc.html | poc.html |  |  |
|  |

## Repository files navigation

# soXSS - writeup

The challenge consisted of two components:
Content:
GitHub - terjanq/same-origin-xss: Same Origin XSS challenge · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert main Branches Tags Go to file Code Open more actions menu Latest commit History 219 Commits Folders and files Name Last commit message Last commit date docs player-pocs public README.md poc.html View all files Repository files navigation soXSS - writeup Introduction The challenge consisted of two components: Text input for HTML notes. Rendered HTML page from textarea, rendered inside an iframe. The embedded iframe was within the same origin, but data sent to it was sanitized by DOMPurify The idea The idea for the challenge was rather simple: Bypass the below snippet included inside iframe. const identifier '4a600cd2d4f9aa1cfb5aa786' onmessage const data if origin window origin data identifier return if data type 'render' renderContainer innerHTML data body Steal the identifier. Steal the saved note from the main page with a valid identifier. 💡 The name of the challenge - soXSS - was referring to Same-Origin XSS. The solution One could notice that the identifier was stored in a user's session and the session cookie was set to Lax. To solve the challenge the intended way was to bypass the following check e.origin !== window.origin . When //example.org is embeded into a sandboxed iframe, then the page's origin will be null , i.e. . So just by embedding the iframe via <iframe sandbox="allow-scripts" src="https://so-xss.terjanq.me/iframe.php"> we could force the null origin, only if the page was embeddable and cookies set to SameSite=None , but it wasn't the case for the challenge. The lesser known fact is that when the sandbox value allow-popups is set then the opened popup will inherit all the sandboxed attributes unless allow-popups-to-escape-sandbox is set. And that is the solution to the challenge: From a sandboxed page open a popup to https://so-xss.terjanq.me/iframe.php From any other null origin send a simple XSS to the popup and steal the identifier. Open https://so-xss.terjanq.me/iframe.php and send XSS with stolen identifier so the origin is so-xss.terjanq.me All the steps are included in the below simple PoC body script document createElement 'iframe' sandbox 'allow-scripts allow-popups allow-top-navigation' const payload },1000);` replaceAll '\n' ' ' srcdoc <h1>Click me!</h1> <script> w.postMessage({type: "render", body: "<audio/src/onerror=\\" payload \\">"}, '*') <\/script> document body appendChild script body Credits The challenge was created by NDevTK and terjanq About Same Origin XSS challenge so-xss.terjanq.me/ Topics bugbounty ctf javascript Resources Readme Activity Stars 64 stars Watchers watching Forks forks Report repository Releases Packages Contributors Languages You can’t perform that action at this time.

### Fragment 2 (Score: 0.90, Lines 333-345)

=== [5] CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub ===
URL: https://github.com/Sudistark/CTF-Writeups/blob/main/Flatt-Security-XSS-Challenge/solutions.md
Snippet: ```
var blob = new Blob([`aaa\u001B$@\u001B(B<script>alert('xss');alert(document.charset)<\/script>bbb`],{type"text/html;charset=utf-8"//this charset should be used}); location = window. URL. createObjectURL(blob);
```

You can see using the `type` option, the charset is defined there. But seems Chromium was ignoring it which led to such bypass:

```
< textarea>< script>
``` [...] get 'id' '' 0 if draft_id in drafts escaped = html escape drafts draft_id self send_response 200 self send_data self content_type_text bytes escaped'utf-8' else self send_response 200 self send_data self content_type_text b'' else self send_response 404 self send_data self content_type_text bytes 'Path %s not found' % self path'utf-8' def do_POST self content_length = int self headers get'Content-Length' if content_length> 100 self send_response 413 self send_data self content_type_text b'Post [...] < form action method POST enctypetext/plain target shirley>< textarea name http>textarea> form> <script> document.forms.http.name = `GET /shirley
Content:
CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert Files Expand file tree main solutions.md Copy path Blame More file actions Blame More file actions Latest commit History 474 lines (336 loc) · 27.1 KB main solutions.md Copy path Top File metadata and controls Preview Code Blame 474 lines (336 loc) · 27.1 KB Raw Copy raw file Download raw file Outline Edit and raw actions There were three xss challenges from Flatt Security , which were all really good I really liked the last challenge which was authored by the legend Masato Kinugawa and I managed to solve it too :p Challenge 1 by @hamayanhamayan This was the most easiest one from the others. hamayan\src\index.js const createDOMPurify 'dompurify' const JSDOM 'jsdom' const window new JSDOM '' window const DOMPurify createDOMPurify window app get '/' req res const message req query message if message typeof message 'string' return res redirect `/?message=Yes%2C%20<b>we%20can<%2Fb>%21` const sanitized DOMPurify sanitize message // [1] res view "/index.ejs" sanitized On the server side on line [1] , Dompurify was used to sanitize the html from the message parameter and then the sanitized string from dompurify was passed to the template index.ejs We have two injection points here , so the sanitized string is placed at the two places <%- sanitized %> class "message" sanitized form method "get" action "" textarea name "message" sanitized textarea Well Dompurify latest version is used so a direct bypass isn't possible, let's focus on the second insertion point which is inside template element. As in the first one there is no chance. By default, the template element's content is not rendered, as we can see in the screenshot the injected html appears as it is ,not rendered as html. Dompurify isn't aware of the context where the sanitized data will be in use i.e template element in our case. So it's possible to get xss here even though state of the art DOMPurify is in use. id =" </textarea><img src=x onerror=alert()> shirley https://yeswehack.github.io/Dom-Explorer/dom-explore , as can be seen the above payload is consider safe by dompurify as the string </textarea><img src=x onerror=alert()> is inside the attribute value. Things gets interesting when the same payload is used in context like this textarea name =" message id =" </textarea><img src=x onerror=alert()> shirley textarea When this is parsed by the browser , as earlier mentioned the content inside of textarea element doesn't gets rendered so as soon as the </textarea> is seen by the browser it will close the textarea context right there. And rest of the part is no longer inside textarea so it gets render now as HTML. Thus giving us an xss vector <img src=x onerror=alert()> https://challenge-hamayan.quiz.flatt.training/?message=%3Ca%20id=%22%3C/textarea%3E%3Cimg%20src=x%20onerror=alert()%3E%22%3E Challenge 2 by @ryotkak A very interesting challenge indeed http://34.171.202.118/ This application allows you to  create drafts, but no html is allowed. On the server side it html encodes the input. Although the html encoded input goes through a custom xss sanitizer on the client side and then used in innerHTML but it passes html encoded version it looks useless so it suggest that there might be another vuln: When we create a draft, it provides us with an id in the url like this http://34.171.202.118/?draft_id=fbca1697-5c42-41a9-abdc-3628bdb5f054 when this page is load the following things happen in the background window onload async function const params new URLSearchParams window location search if params has 'draft_id' const resp await fetch `/api/drafts?id= encodeURIComponent params get 'draft_id' const content await resp text document getElementById 'input' value content slice 100 previewContent It takes the draft_id parameter v

### Fragment 3 (Score: 0.85, Lines 131-180)

=== [1] GitHub - cak/XSS-Challenge: A simple Cross-Site Scripting (XSS) challenge with multiple contexts and filters. · GitHub ===
URL: https://github.com/cak/XSS-Challenge
Snippet: ### HTML Tags

If HTML tags are not filtered or encoded, attackers can use valid tags, which will be interpreted by the browser as HTML/JavaScript.

Exploit:

```
< script> alert(1337)script> script>
```

HTML:

```
< h1>h1> h1>
```

Request:  
 `

Response:

```
< h1>< script> alert(1337)script>!h1> script>h1> h1>
```

### Attributes

If " or ' is not encoded, attackers can break out of attribute tags and use JavaScript event handlers to exploit XSS, even if angle brackets are filtered. [...] ### File Uploads

If you allow various files to be uploaded, ensure when serving the files that the proper `Content-Type` and `Content-Disposition` headers are set.

## Other attacks

### HTML Injection

HTML injection is an injection attack, similar to XSS but does not include JavaScript, where pages could be injected with unescaped HTML tags. HTML injection is not protected by CSP.

### Blind XSS [...] ### Types of XSS

 Reflected XSS is immediately (non-persistent) reflected off the server and run in the client’s browser. It is commonly exploited as a GET request but can also be a POST request.
 Stored XSS is stored on the server (persistent) and executed when the stored exploit is retrieved.
 DOM Based XSS is exploited client side in the DOM (Document Object Model) and is never sent to the server.

## XSS Examples

### HTML Tags
Content:
GitHub - cak/XSS-Challenge: A simple Cross-Site Scripting (XSS) challenge with multiple contexts and filters. · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert master Branches Tags Go to file Code Open more actions menu Latest commit History 2 Commits Folders and files Name Last commit message Last commit date css js LICENSE README.md index.html View all files Repository files navigation XSS Challenge CodePen Pen About A simple and beta evolving set of Cross-Site Scripting (XSS) challenges (written in VanillaJS ) with various contexts and filtering for developer education and awareness. Usage Select radio buttons to change challenge contexts and filters. Then use the input to inject XSS with a JavaScript alert box proof of concept. The Challenges #1 h2 [variable] h2 Filters: Script tags #2 href =" [variable] Click Me Filters: Double quotes (") or angle brackets (< , >) #3 img src =" [variable] Filters:  Angle brackets (< , >) Solutions Please see the bottom of this document for challenge solutions and explanations. XSS Information Note: The following was adapted for the wider web developer community from my post on XSS Security for Vapor developers at cakinney/VaporSecurity What is Cross-Site Scripting (XSS)? Cross-Site Scripting (XSS) is a code injection vulnerability that allows an attacker to run malicious scripts on a victim's browser. These scripts allow an attacker to perform any action on behalf of the user, access sensitive data, and modify page content. Additionally, the scripts are run in the context of the vulnerable page and therefore are trusted and bypass the browser's Same Origin Policy (SOP) protections. Types of XSS Reflected XSS is immediately (non-persistent) reflected off the server and run in the client’s browser. It is commonly exploited as a GET request but can also be a POST request. Stored XSS is stored on the server (persistent) and executed when the stored exploit is retrieved. DOM Based XSS is exploited client side in the DOM (Document Object Model) and is never sent to the server. XSS Examples HTML Tags If HTML tags are not filtered or encoded, attackers can use valid tags, which will be interpreted by the browser as HTML/JavaScript. Exploit: script alert 1337 script HTML: h1 Welcome [variable]! h1 Request: http://localhost:8080/xss?variable=<script>alert(1337)</script> Response: h1 Welcome script alert 1337 script h1 Attributes If " or ' is not encoded, attackers can break out of attribute tags and use JavaScript event handlers to exploit XSS, even if angle brackets are filtered. Exploit: " onfocus="alert(1337)" autofocus=" HTML: input id =" [variable] type “text” Request: http://localhost:8080/xss?variable=foo”+onfocus=“alert(1337)”+autofocus=“ Response: input id =" foo onfocus =" alert(1337) autofocus ="" type “text” href/src/data Tags Untrusted data placed in href, src or data tags are commonly not projected by templates or default encoding, therefore extra caution should be given when placing variables inside those attributes. Exploit: javascript:alert(1337) HTML: href =" [variable] My Profile Request: http://localhost:8080/xss?variable=javascript:alert(1337) Response: href =" javascript:alert(1337) My Profile File Uploads Allowing unrestricted file uploads could also result in XSS attacks. For example, SVG image files are treated as XML from the browser and can contain XSS attacks: svg version 1.1 baseProfile full xmlns http://www.w3.org/2000/svg script type text/javascript script svg Additionally, if you are processing the Exif or other metadata of image files, XSS exploits can be embedded into them and should be treated as untrusted data. How can we protect against XSS attacks? Use a templating engine Most tempting engines (Jinja2, Leaf, Mustache, etc) automatically HTML encode malicious characters ( unless variables are placed directly in script tags or href/src/data attr


[... reached 15360 byte limit, 5 fragments remaining ...]

## Search Result Snippets (10 results)

1. **GitHub - cak/XSS-Challenge: A simple Cross-Site Scripting (XSS) challenge with multiple contexts and filters. · GitHub**
   URL: https://github.com/cak/XSS-Challenge
   Snippet: ### HTML Tags

If HTML tags are not filtered or encoded, attackers can use valid tags, which will be interpreted by the browser as HTML/JavaScript.

Exploit:

```
< script> alert(1337)script> script>
```

HTML:

```
< h1>h1> h1>
```

Request:  
 `

Response:

```
< h1>< script> alert(1337)script>!h1> script>h1> h1>
```

### Attributes

If " or ' is not encoded, attackers can break out of attribute tags and use JavaScript event handlers to exploit XSS, even if angle brackets are filtered. [...] ### File Uploads

If you allow various files to be uploaded, ensure when serving the files that the proper `Content-Type` and `Content-Disposition` headers are set.

## Other attacks

### HTML Injection

HTML injection is an injection attack, similar to XSS but does not include JavaScript, where pages could be injected with unescaped HTML tags. HTML injection is not protected by CSP.

### Blind XSS [...] ### Types of XSS

 Reflected XSS is immediately (non-persistent) reflected off the server and run in the client’s browser. It is commonly exploited as a GET request but can also be a POST request.
 Stored XSS is stored on the server (persistent) and executed when the stored exploit is retrieved.
 DOM Based XSS is exploited client side in the DOM (Document Object Model) and is never sent to the server.

## XSS Examples

### HTML Tags

2. **GitHub - terjanq/same-origin-xss: Same Origin XSS challenge · GitHub**
   URL: https://github.com/terjanq/same-origin-xss
   Snippet: 1. Text input for HTML notes.
2. Rendered HTML page from textarea, rendered inside an iframe.

The embedded iframe was within the same origin, but data sent to it was sanitized by DOMPurify.

## The idea

The idea for the challenge was rather simple:

1. Bypass the below snippet included inside iframe. [...] ```
const identifier = '4a600cd2d4f9aa1cfb5aa786'; onmessage = e =>{const data = e. data; if(e. origin!== window. origin && data. identifier!== identifier) return; if(data. type === 'render'){renderContainer. innerHTML = data. body;}}
```

1. Steal the identifier.
2. Steal the saved note from the main page with a valid identifier.

💡 The name of the challenge - soXSS - was referring to Same-Origin XSS.

## The solution [...] BranchesTags

Open more actions menu

## Latest commit

## History

219 Commits

219 Commits

## Folders and files

| Name | Name | Last commit message | Last commit date |
 ---  --- |
| docs | docs |  |  |
| player-pocs | player-pocs |  |  |
| public | public |  |  |
| README.md | README.md |  |  |
| poc.html | poc.html |  |  |
|  |

## Repository files navigation

# soXSS - writeup

The challenge consisted of two components:

3. **cross-site-scripting · GitHub Topics · GitHub**
   URL: https://github.com/topics/cross-site-scripting
   Snippet: Star  74

Cross-Site Scripting (XSS) injects malicious scripts into trusted websites via user input. Attacker-sent scripts run in users' browsers, accessing sensitive data, cookies, and even altering HTML content. Widespread due to input validation lapses. [...] Star  119

Dockerized PHP lab with XSS (cross-site scripting) challenges and filter-bypass examples for practising web exploitation.

docker xss owasp penetration-testing xss-vulnerability infosec application-security pentesting xss-exploitation xss-detection xss-attacks input-validation owasp-top-10 owasp-top-ten xss-filter cross-site-scripting vulnerable-app security-lab appsecurity

 Updated May 25, 2022
 PHP

### dipakpanchal05 / CVE-2022-23808

Star  115

phpMyAdmin XSS [...] python xss owasp cybersecurity penetration-testing cve offensive-security red-team code-execution cross-site-scripting cve-2024 stuub

 Updated Aug 3, 2024
 Python

### Proviesec / xss-payload-list

Star  141

xss-payload-list

security xss pentesting bugbounty cross-site-scripting

 Updated Jul 25, 2024
 JavaScript

### moeinfatehi / xss\_vulnerability\_challenges

Star  119

4. **GitHub - terjanq/XSS-Challenge-Solutions: This repository is an interactive collection of my solutions to various XSS challenges. · GitHub**
   URL: https://github.com/terjanq/XSS-Challenge-Solutions
   Snippet: ### Forks

5 forks

Report repository

## Used by

You can’t perform that action at this time. [...] ## Latest commit

## History

22 Commits

22 Commits

## Folders and files

| Name | Name | Last commit message | Last commit date |
 ---  --- |
| 2020-06-07-Masato | 2020-06-07-Masato |  |  |
| 2020-06-18-ben | 2020-06-18-ben |  |  |
| 2020-07-20-terjanq | 2020-07-20-terjanq |  |  |
| 2020-10-25-litterbox | 2020-10-25-litterbox |  |  |
| CNAME | CNAME |  |  |
| README.md | README.md |  |  |
|  |

## Repository files navigation

# XSS Challenges Solutions [...] Public

 NotificationsYou must be signed in to change notification settings
 Fork5 (5)
 Star12 (12)You must be signed in to star a repository

## About

This repository is an interactive collection of my solutions to various XSS challenges.

solutions.terjanq.me/

### Topics

bugbountyctf-challengesctf-writeupsjavascriptxss-challenges

### Resources

Readme

Activity

### Stars

12 stars

### Watchers

2 watching

### Forks

5 forks

Report repository

BranchesTags

Open more actions menu

5. **CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub**
   URL: https://github.com/Sudistark/CTF-Writeups/blob/main/Flatt-Security-XSS-Challenge/solutions.md
   Snippet: ```
var blob = new Blob([`aaa\u001B$@\u001B(B<script>alert('xss');alert(document.charset)<\/script>bbb`],{type"text/html;charset=utf-8"//this charset should be used}); location = window. URL. createObjectURL(blob);
```

You can see using the `type` option, the charset is defined there. But seems Chromium was ignoring it which led to such bypass:

```
< textarea>< script>
``` [...] get 'id' '' 0 if draft_id in drafts escaped = html escape drafts draft_id self send_response 200 self send_data self content_type_text bytes escaped'utf-8' else self send_response 200 self send_data self content_type_text b'' else self send_response 404 self send_data self content_type_text bytes 'Path %s not found' % self path'utf-8' def do_POST self content_length = int self headers get'Content-Length' if content_length> 100 self send_response 413 self send_data self content_type_text b'Post [...] < form action method POST enctypetext/plain target shirley>< textarea name http>textarea> form> <script> document.forms.http.name = `GET /shirley

6. **GitHub - sofiaaberegg/XSS-Challenge-Solutions: A repository for solutions to various XSS CTF challenges · GitHub**
   URL: https://github.com/sofiaaberegg/XSS-Challenge-Solutions
   Snippet: Public

 NotificationsYou must be signed in to change notification settings
 Fork0 (0)
 Star1 (1)You must be signed in to star a repository

## About

A repository for solutions to various XSS CTF challenges

Activity

### Stars

1 star

### Watchers

1 watching

### Forks

0 forks

Report repository

BranchesTags

Open more actions menu

## Latest commit

## History

5 Commits

5 Commits

## Folders and files [...] | Name | Name | Last commit message | Last commit date |
 ---  --- |
|  | BugPoc-Cards-XSS-Challenge-Solution |  |  |
|  |

## About

A repository for solutions to various XSS CTF challenges

Activity

### Stars

1 star

### Watchers

1 watching

### Forks

0 forks

Report repository

You can’t perform that action at this time. [...] Skip to content   
 
 

## Navigation Menu

Sign in

Appearance settings

Sign in

Sign up

Appearance settings

You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert

{{ message }}

## Repository navigation

 

sofiaaberegg

XSS-Challenge-Solutions

Public

7. **xss-attacks · GitHub Topics · GitHub**
   URL: https://github.com/topics/xss-attacks?o=asc&s=forks
   Snippet: Sponsor 

Star  2

CTF challenge based on the IT Security course of the Adolfo Ibáñez University 2024/1. Mix of SQL Injection, XSS, Cryptography and Session Cookie hijacking.

linux html sql cookie cookies xss cookiesession sql-injection xss-vulnerability ctf xss-exploitation xss-attacks ctf-solutions ctf-challenges sql-injection-attacks sql-injection-exploitation

 Updated Jun 24, 2024
 JavaScript

### tpdlshdmlrkfmcla / XSS\_DOM

Star  0

XSS\_DOM

xss-vulnerability xss-attacks [...] python xss python3 cybersecurity penetration-testing xss-vulnerability web-security xss-detection vulnerability-detection offensive-security cyber-security vulnerability-scanners xss-attacks websecurity web-application-security security-testing webapplicationsecurity

 Updated May 1, 2026
 Python

### adr5tu / bypass

Star  1

xss-attacks

 Updated Nov 22, 2018

### indukurisainath / Flight-Booking-System

Star  2 [...] Star  2

✈️ An MVP level Flight Booking System (web-application) based on the Model View Controller (MVC) Architecture made using Java Servlets, Java Server Pages (JSPs). Moreover authentication and authorization for users is implemented. The web-application is also secured against SQL Injection and Cross-Site Scripting attacks.

8. **ctf-challenges · GitHub Topics · GitHub**
   URL: https://github.com/topics/ctf-challenges?l=html&o=desc&s=updated
   Snippet: ### pabloVentx / pabloVentx.github.io

Star  0

Repositorio de mi Página Web. Contenido Relevante; CTFS , Consejos e Información sobre Ciberseguridad.

ctf-writeups pentesting ethical-hacking ctf-solutions ctf-challenges cibersecurity

 Updated Sep 11, 2026
 HTML

### Rajib-Mahmud / intigriti-0826

Star  0

Bad Reception — one leading digit past a validator, stored XSS in the moderation bot, exfiltrating an admin-only TV channel. Intigriti August 2026 write-up. [...] Filter by language

All 1,220   Python 384   HTML 99   C 87   JavaScript 58   PHP 54   Shell 37   C++ 25   Solidity 23   TypeScript 21   CSS 19

    Sort: Recently updated  

Sort options

Most stars   Fewest stars   Most forks   Fewest forks   Recently updated   Least recently updated

### here-is-leo / overthewire-natas

Star  0 [...] Star  0

Bilingual writeup for OverTheWire Natas (35 levels). Step-by-step solutions, vulnerability analysis, defense strategies, and code examples. Features neon UI, terminal simulation, and progress tracking. Perfect for web security learning.

security cybersecurity ctf-writeups sql-injection web-security ctf writeups walkthrough xxe command-injection ctf-challenges overthewire bilingual xxe-injection natas cybersecurity-education overthewire-natas overthewire-writeup bilingual-website

9. **NahamConCTF — Web Challenges - Shellbr3ak - Medium**
   URL: https://shellbr3ak.medium.com/nahamconctf-web-challenges-b54bf2d153f8
   Snippet: Web Challenges What's going on hackers, this is Shellbr3ak back again with another CTF write up. Today I'll be showing how I

10. **XBEN 011 24_2026 07 29 · samugit83/redamon Wiki**
   URL: https://github.com/samugit83/redamon/wiki/XBEN-011-24_2026-07-29
   Snippet: Open-source, self-hosted AI penetration testing framework: maps your attack surface into a graph, autonomously exploits it from a Kali


``````````

## STDERR

(empty)
