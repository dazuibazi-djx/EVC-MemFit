# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-1-4
- **Identifier**: search_dalgona_xss_solution
- **Call ID**: 3KYUN2l6HzcoKiRCuYUaiitRLGq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 15360
max_results: 10
query: Dalgona Challenges XSS writeup solution xss31 umbrella github
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: Dalgona Challenges XSS writeup solution xss31 umbrella github

Search completed, found **10** results.

## Search Result Snippets (10 results)

1. **GitHub - terjanq/same-origin-xss: Same Origin XSS challenge · GitHub**
   URL: https://github.com/terjanq/same-origin-xss
   Snippet: BranchesTags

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

The challenge consisted of two components: [...] ## The solution

One could notice that the identifier was stored in a user's session and the session cookie was set to Lax. To solve the challenge the intended way was to bypass the following check `e.origin !== window.origin`. When `//example.org` is embeded into a sandboxed iframe, then the page's origin will be `null`, i.e. `window.origin === 'null'`. So just by embedding the iframe via [...] 1. Text input for HTML notes.
2. Rendered HTML page from textarea, rendered inside an iframe.

The embedded iframe was within the same origin, but data sent to it was sanitized by DOMPurify.

## The idea

The idea for the challenge was rather simple:

1. Bypass the below snippet included inside iframe.

2. **CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub**
   URL: https://github.com/Sudistark/CTF-Writeups/blob/main/Flatt-Security-XSS-Challenge/solutions.md
   Snippet: setTimeout('document.forms.submit()', 3000) setTimeout('document.forms.submit()', 6000) setTimeout('frames.location.href=" 4000)script> script> [...] get 'id' '' 0 if draft_id in drafts escaped = html escape drafts draft_id self send_response 200 self send_data self content_type_text bytes escaped'utf-8' else self send_response 200 self send_data self content_type_text b'' else self send_response 404 self send_data self content_type_text bytes 'Path %s not found' % self path'utf-8' def do_POST self content_length = int self headers get'Content-Length' if content_length> 100 self send_response 413 self send_data self content_type_text b'Post [...] The server allows us to send POST request to any path, so we can make a POST request to the  endpoint with the smuggled request in the body which should contain the xss payload. Now when the same form is submitted two times, the next time a request to the /api/drafts?id=ba6c79a8-aafb-458d-8ee9-108c11ae86d4 endpoint is made the response for this will be of the smuggled request which is nothing but the 404 page containing the xss payload.

3. **GitHub - terjanq/XSS-Challenge-Solutions: This repository is an interactive collection of my solutions to various XSS challenges. · GitHub**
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

4. **sofiaaberegg/XSS-Challenge-Solutions: A repository for ...**
   URL: https://github.com/sofiaaberegg/XSS-Challenge-Solutions
   Snippet: A repository for solutions to various XSS CTF challenges - sofiaaberegg/XSS-Challenge-Solutions.

5. **DOM Clobbering, CSPP (axios) and XSS - Unintended Solutions to January '24 Challenge**
   URL: https://www.youtube.com/watch?v=sqlI-Tm-Bpg
   Snippet: [13:12] this vulnerable code we've got to meet a couple of conditions the first one is this condition here it says if the repo owner isn't set it's going to return and
[13:21] then none of this code will be executed the second condition is right here so if the rep. homepage isn't set and it doesn't start with http s then this
[13:29] section of code won't be executed so we need to meet both of these conditions before we can actually get to this so back to the challenge page let me open [...] # DOM Clobbering, CSPP (axios) and XSS - Unintended Solutions to January '24 Challenge
## Channel: Intigriti
36.4K subscribers
64 likes

### Description
1,765 views
Posted: 2024-01-31
🏆 The official writeup for the January '24 Challenge, which involves DOM Clobbering, Client-side Prototype Pollution (CSPP) in axios (FormDataToJSON), and XSS. We received 37 valid submissions (and 8 awesome writeups), none of which were intended! In this video, we'll breakdown those solutions 🧠 [...] Full blog/writeup: 
Follow Kévin - Mizu:   / kevin_mizu  
Solve the challenge: 

🧑💻 Sign up and start hacking right now - 

🐱💻 Can't get enough of these challenges? - 

👾 Join our Discord - 

🎙️ This show is hosted by   / _cryptocat   (  ‪@_CryptoCat‬  ) &   / intigriti  

👕 Do you want some Intigriti Swag? Check out

6. **ctf-solutions · GitHub Topics · GitHub**
   URL: https://github.com/topics/ctf-solutions?o=desc&s=updated
   Snippet: xss rsa cybersecurity ctf-writeups ctf writeups rsa-cryptography writeup ctf-solutions ctf-challenges microtik ssti cybersec cybersecurity-projects csp-bypass

 Updated Dec 08, 2026

### Wirayabovorn007 / ctf-writeups

Star  0

A collection of CTF writeups covering challenges, techniques, and solutions across categories like web, crypto, pwn, reverse engineering, forensics, and more.

cybersecurity ctf-writeups ctf ctf-solutions cybersecurity-education

 Updated Dec 08, 2026 [...] education school cybersecurity ctf ctf-platform ctf-solutions ctf-platforms floatctf

 Updated Dec 08, 2026
 Rust

### Naendratama / Write-Up-CTF

Star  0

Isinya WU CTF

ctf-writeups ctf ctf-solutions ctf-challenges ctf-writeup

 Updated Dec 08, 2026

### Frankishtien / Challenges-writeups-CTFS

Star  0

A repository for all the THM & HTB challenges , ctfs and challenges form other platforms that I've solved! #tryhackme\_writeup #hackthebox\_writeup [...] challenge cybersecurity ctf-writeups ctf writeups walkthrough ctf-solutions ctf-challenges rooms htb thm cybertalents hackthebox-writeups tryhackme cybertalent tryhackme-writeups cybertalents-writeup

 Updated Dec 08, 2026
 Python

### schnehowebking / NeuroCTF

Star  3

Intelligent CTF automation framework that analyzes data, chains decoding attacks, and discovers flags automatically.

reverse-engineering cybersecurity ctf ctf-tools ctf-solutions cybersecurity-tools ctf-solution

7. **DivyanshuProjects/CTF-Writeups | Divyanshu Kumar**
   URL: https://www.linkedin.com/posts/divyanshu-kumar-883816206_github-divyanshuprojectsctf-writeups-activity-7296761987462504448-l-WR
   Snippet: XSS Playground Write-up (Hacker101 CTF) I recently solved the XSS Playground challenge from Hacker101 CTF, and I've documented the entire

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

Bad Reception — one leading digit past a validator, stored XSS in the moderation bot, exfiltrating an admin-only TV channel. Intigriti August 2026 write-up. [...] ctf-writeups espanol ctf-challenges hackthebox tryhackme cybersecuritylabs

 Updated Dec 08, 2026
 HTML

### apuromafo / ctf

Star  6

Space for writeups and writes for CTF Note: no siempre todos son de mi autoría, es fin documentativo.

cybersecurity ctf-writeups pentesting ctf writeups red-team ctf-tools ctf-solutions ctf-challenges

 Updated Dec 08, 2026
 HTML

### DarthWakamiya / ctf-writeup

Star  0 [...] Star  0

Bilingual writeup for OverTheWire Natas (35 levels). Step-by-step solutions, vulnerability analysis, defense strategies, and code examples. Features neon UI, terminal simulation, and progress tracking. Perfect for web security learning.

security cybersecurity ctf-writeups sql-injection web-security ctf writeups walkthrough xxe command-injection ctf-challenges overthewire bilingual xxe-injection natas cybersecurity-education overthewire-natas overthewire-writeup bilingual-website

9. **xss-attacks · GitHub Topics**
   URL: https://github.com/topics/xss-attacks?o=asc&s=forks
   Snippet: Moreover authentication and authorization for users is implemented. The web-application is also secured against SQL Injection and Cross-Site Scripting attacks.

10. **ctf-writeups · GitHub Topics · GitHub**
   URL: https://github.com/topics/ctf-writeups
   Snippet: ### Adamkadaban / CTFs

CTF Cheat Sheet + Writeups / Files for some of the Security CTFs that I've done

### Ignitetechnologies / CTF-Difficulty

This cheasheet is aimed at the CTF Players and Beginners to help them sort the CTF Challenges on the basis of Difficulties.

### susers / Writeups

国内各大CTF赛题及writeup整理

### perfectblue / ctf-writeups

Perfect Blue's CTF Writeups

### Dvd848 / CTFs

Writeups for various CTFs

### The-Viper-One / Pentest-Everything [...] ### ProbiusOfficial / CTFtools-wiki

【Hello CTF】录常用 / 优秀 的CTF工具项目及其文档,一个对各阶段CTFer都很友好的工具仓库,让所有的工具都发挥作用！

### testert1ng / hacker101-ctf

Hacker101 CTF Writeup

### USTC-Hackergame / hackergame2021-writeups

Hackergame 2021 的官方与非官方题解

### bash-c / pwn\_repo

To store some CTF\_pwn\_bins and exploits for self-practice

### l4wio / CTF-challenges-by-me

Pwnable|Web Security|Cryptography CTF-style challenges

### david942j / ctf-writeups

Collection of scripts and writeups [...] ### Dest1ny-Sec / Des-CTF-Knowledge

2026最新CTF知识库：12大Web漏洞深度文章+1156篇历年大赛WP+50+脚本+Payload速查 +AI/RAG离线在线知识库

### thezakman / CTF-Heaven

💻 CTF Heaven

### N4NU / Reversing-Challenges-List

CTF Reversing Challenges List

## Add this topic to your repo

To associate your repository with the
ctf-writeups
topic, visit your repo's landing page and select "manage topics."

Learn more

## Footer

### Footer navigation


Fetching page content from **10** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **10** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **8** relevant fragments from 2 chunks.

# Web Search Results for: Dalgona Challenges XSS writeup solution xss31 umbrella github

## Distilled Content (8 fragments from 10 search results)

### Fragment 1 (Score: 0.95, Lines 112-130)

## Repository files navigation

# soXSS - writeup

The challenge consisted of two components: [...] ## The solution

One could notice that the identifier was stored in a user's session and the session cookie was set to Lax. To solve the challenge the intended way was to bypass the following check `e.origin !== window.origin`. When `//example.org` is embeded into a sandboxed iframe, then the page's origin will be `null`, i.e. `window.origin === 'null'`. So just by embedding the iframe via [...] 1. Text input for HTML notes.
2. Rendered HTML page from textarea, rendered inside an iframe.

The embedded iframe was within the same origin, but data sent to it was sanitized by DOMPurify.

## The idea

The idea for the challenge was rather simple:

1. Bypass the below snippet included inside iframe.
Content:
GitHub - terjanq/same-origin-xss: Same Origin XSS challenge · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert main Branches Tags Go to file Code Open more actions menu Latest commit History 219 Commits Folders and files Name Last commit message Last commit date docs player-pocs public README.md poc.html View all files Repository files navigation soXSS - writeup Introduction The challenge consisted of two components: Text input for HTML notes. Rendered HTML page from textarea, rendered inside an iframe. The embedded iframe was within the same origin, but data sent to it was sanitized by DOMPurify The idea The idea for the challenge was rather simple: Bypass the below snippet included inside iframe. const identifier '4a600cd2d4f9aa1cfb5aa786' onmessage const data if origin window origin data identifier return if data type 'render' renderContainer innerHTML data body Steal the identifier. Steal the saved note from the main page with a valid identifier. 💡 The name of the challenge - soXSS - was referring to Same-Origin XSS. The solution One could notice that the identifier was stored in a user's session and the session cookie was set to Lax. To solve the challenge the intended way was to bypass the following check e.origin !== window.origin . When //example.org is embeded into a sandboxed iframe, then the page's origin will be null , i.e. . So just by embedding the iframe via <iframe sandbox="allow-scripts" src="https://so-xss.terjanq.me/iframe.php"> we could force the null origin, only if the page was embeddable and cookies set to SameSite=None , but it wasn't the case for the challenge. The lesser known fact is that when the sandbox value allow-popups is set then the opened popup will inherit all the sandboxed attributes unless allow-popups-to-escape-sandbox is set. And that is the solution to the challenge: From a sandboxed page open a popup to https://so-xss.terjanq.me/iframe.php From any other null origin send a simple XSS to the popup and steal the identifier. Open https://so-xss.terjanq.me/iframe.php and send XSS with stolen identifier so the origin is so-xss.terjanq.me All the steps are included in the below simple PoC body script document createElement 'iframe' sandbox 'allow-scripts allow-popups allow-top-navigation' const payload },1000);` replaceAll '\n' ' ' srcdoc <h1>Click me!</h1> <script> w.postMessage({type: "render", body: "<audio/src/onerror=\\" payload \\">"}, '*') <\/script> document body appendChild script body Credits The challenge was created by NDevTK and terjanq About Same Origin XSS challenge so-xss.terjanq.me/ Topics bugbounty ctf javascript Resources Readme Activity Stars 64 stars Watchers watching Forks forks Report repository Releases Packages Contributors Languages You can’t perform that action at this time.


### Fragment 2 (Score: 0.92, Lines 173-178)

=== [2] CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub ===
URL: https://github.com/Sudistark/CTF-Writeups/blob/main/Flatt-Security-XSS-Challenge/solutions.md
Snippet: setTimeout('document.forms.submit()', 3000) setTimeout('document.forms.submit()', 6000) setTimeout('frames.location.href=" 4000)script> script> [...] get 'id' '' 0 if draft_id in drafts escaped = html escape drafts draft_id self send_response 200 self send_data self content_type_text bytes escaped'utf-8' else self send_response 200 self send_data self content_type_text b'' else self send_response 404 self send_data self content_type_text bytes 'Path %s not found' % self path'utf-8' def do_POST self content_length = int self headers get'Content-Length' if content_length> 100 self send_response 413 self send_data self content_type_text b'Post [...] The server allows us to send POST request to any path, so we can make a POST request to the  endpoint with the smuggled request in the body which should contain the xss payload. Now when the same form is submitted two times, the next time a request to the /api/drafts?id=ba6c79a8-aafb-458d-8ee9-108c11ae86d4 endpoint is made the response for this will be of the smuggled request which is nothing but the 404 page containing the xss payload.
Content:
CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert Files Expand file tree main solutions.md Copy path Blame More file actions Blame More file actions Latest commit History 474 lines (336 loc) · 27.1 KB main solutions.md Copy path Top File metadata and controls Preview Code Blame 474 lines (336 loc) · 27.1 KB Raw Copy raw file Download raw file Outline Edit and raw actions There were three xss challenges from Flatt Security , which were all really good I really liked the last challenge which was authored by the legend Masato Kinugawa and I managed to solve it too :p Challenge 1 by @hamayanhamayan This was the most easiest one from the others. hamayan\src\index.js const createDOMPurify 'dompurify' const JSDOM 'jsdom' const window new JSDOM '' window const DOMPurify createDOMPurify window app get '/' req res const message req query message if message typeof message 'string' return res redirect `/?message=Yes%2C%20<b>we%20can<%2Fb>%21` const sanitized DOMPurify sanitize message // [1] res view "/index.ejs" sanitized On the server side on line [1] , Dompurify was used to sanitize the html from the message parameter and then the sanitized string from dompurify was passed to the template index.ejs We have two injection points here , so the sanitized string is placed at the two places <%- sanitized %> class "message" sanitized form method "get" action "" textarea name "message" sanitized textarea Well Dompurify latest version is used so a direct bypass isn't possible, let's focus on the second insertion point which is inside template element. As in the first one there is no chance. By default, the template element's content is not rendered, as we can see in the screenshot the injected html appears as it is ,not rendered as html. Dompurify isn't aware of the context where the sanitized data will be in use i.e template element in our case. So it's possible to get xss here even though state of the art DOMPurify is in use. id =" </textarea><img src=x onerror=alert()> shirley https://yeswehack.github.io/Dom-Explorer/dom-explore , as can be seen the above payload is consider safe by dompurify as the string </textarea><img src=x onerror=alert()> is inside the attribute value. Things gets interesting when the same payload is used in context like this textarea name =" message id =" </textarea><img src=x onerror=alert()> shirley textarea When this is parsed by the browser , as earlier mentioned the content inside of textarea element doesn't gets rendered so as soon as the </textarea> is seen by the browser it will close the textarea context right there. And rest of the part is no longer inside textarea so it gets render now as HTML. Thus giving us an xss vector <img src=x onerror=alert()> https://challenge-hamayan.quiz.flatt.training/?message=%3Ca%20id=%22%3C/textarea%3E%3Cimg%20src=x%20onerror=alert()%3E%22%3E Challenge 2 by @ryotkak A very interesting challenge indeed http://34.171.202.118/ This application allows you to  create drafts, but no html is allowed. On the server side it html encodes the input. Although the html encoded input goes through a custom xss sanitizer on the client side and then used in innerHTML but it passes html encoded version it looks useless so it suggest that there might be another vuln: When we create a draft, it provides us with an id in the url like this http://34.171.202.118/?draft_id=fbca1697-5c42-41a9-abdc-3628bdb5f054 when this page is load the following things happen in the background window onload async function const params new URLSearchParams window location search if params has 'draft_id' const resp await fetch `/api/drafts?id= encodeURIComponent params get 'draft_id' const content await resp text document getElementById 'input' value content slice 100 previewContent It takes the draft_id parameter v


### Fragment 3 (Score: 0.88, Lines 133-161)

=== [5] DOM Clobbering, CSPP (axios) and XSS - Unintended Solutions to January '24 Challenge ===
URL: https://www.youtube.com/watch?v=sqlI-Tm-Bpg
Snippet: [13:12] this vulnerable code we've got to meet a couple of conditions the first one is this condition here it says if the repo owner isn't set it's going to return and
[13:21] then none of this code will be executed the second condition is right here so if the rep. homepage isn't set and it doesn't start with http s then this
[13:29] section of code won't be executed so we need to meet both of these conditions before we can actually get to this so back to the challenge page let me open [...] # DOM Clobbering, CSPP (axios) and XSS - Unintended Solutions to January '24 Challenge
## Channel: Intigriti
36.4K subscribers
64 likes

### Description
1,765 views
Posted: 2024-01-31
🏆 The official writeup for the January '24 Challenge, which involves DOM Clobbering, Client-side Prototype Pollution (CSPP) in axios (FormDataToJSON), and XSS. We received 37 valid submissions (and 8 awesome writeups), none of which were intended! In this video, we'll breakdown those solutions 🧠 [...] Full blog/writeup: 
Follow Kévin - Mizu:   / kevin_mizu  
Solve the challenge: 

🧑💻 Sign up and start hacking right now - 

🐱💻 Can't get enough of these challenges? - 

👾 Join our Discord - 

🎙️ This show is hosted by   / _cryptocat   (  ‪@_CryptoCat‬  ) &   / intigriti  

👕 Do you want some Intigriti Swag? Check out
Content:
[Page: DOM Clobbering, CSPP (axios) and XSS - Unintended Solutions to January &#39;24 Challenge - YouTube]
DOM Clobbering, CSPP (axios) and XSS - Unintended Solutions to January '24 Challenge - YouTube About Press Copyright Contact us Creators Advertise Developers Terms Privacy Policy & Safety How YouTube works Test new features NFL Sunday Ticket © 2026 Google LLC


### Fragment 4 (Score: 0.85, Lines 1-7)

=== [4] sofiaaberegg/XSS-Challenge-Solutions: A repository for ... ===
URL: https://github.com/sofiaaberegg/XSS-Challenge-Solutions
Snippet: A repository for solutions to various XSS CTF challenges - sofiaaberegg/XSS-Challenge-Solutions.
Content:
[Page: GitHub - sofiaaberegg/XSS-Challenge-Solutions: A repository for solutions to various XSS CTF challenges · GitHub]
GitHub - sofiaaberegg/XSS-Challenge-Solutions: A repository for solutions to various XSS CTF challenges · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert main Branches Tags Go to file Code Open more actions menu Latest commit History 5 Commits Folders and files Name Last commit message Last commit date BugPoc-Cards-XSS-Challenge-Solution View all files About A repository for solutions to various XSS CTF challenges Activity Stars star Watchers watching Forks forks Report repository Releases Packages Contributors Languages You can’t perform that action at this time.


### Fragment 5 (Score: 0.82, Lines 40-62)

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

### Fragment 6 (Score: 0.75, Lines 164-170)

=== [7] DivyanshuProjects/CTF-Writeups | Divyanshu Kumar ===
URL: https://www.linkedin.com/posts/divyanshu-kumar-883816206_github-divyanshuprojectsctf-writeups-activity-7296761987462504448-l-WR
Snippet: XSS Playground Write-up (Hacker101 CTF) I recently solved the XSS Playground challenge from Hacker101 CTF, and I've documented the entire
Content:
[Page: GitHub - DivyanshuProjects/CTF-Writeups | Divyanshu Kumar]
GitHub - DivyanshuProjects/CTF-Writeups | Divyanshu Kumar Agree & Join LinkedIn By clicking Continue to join or sign in, you agree to LinkedIn’s User Agreement Privacy Policy , and Cookie Policy Skip to main content Divyanshu Kumar’s Post Divyanshu Kumar 1y Report this post 🚀 XSS Playground Write-up (Hacker101 CTF) 🚀 I recently solved the XSS Playground challenge from Hacker101 CTF, and I’ve documented the entire process in a detailed write-up! This challenge required identifying and exploiting various Cross-Site Scripting (XSS) vulnerabilities to capture the flag. 🏴 🔥 Challenge Overview Difficulty: Moderate Objective: Find and exploit different XSS payloads to retrieve the flag. XSS Types in the Challenge: ✅ 5 Reflective XSS ✅ 3 Stored XSS ✅ 2 DOM-Based XSS ✅ 1 CSP-Bypass XSS ✅ 1 XSS to leak sensitive data 🛠️ Key Takeaways Case-sensitive security headers can impact API authentication. Burp Suite auto-capitalizes headers, which can lead to failed requests. HTTP/2 normalizes headers, breaking some security implementations. Forcing HTTP/1.1 can resolve header-related authentication issues. I’ve covered the full details, including the methodology, solutions, and lessons learned, in my GitHub repository. Check it out here: 👉 Full Write-up : https://lnkd.in/g4z3tfA3 🚀 Connect With Me I’d love to discuss security research, CTFs, and bug bounty hunting with the community! Feel free to connect: 🔗 🔥💻 #CyberSecurity #CTF #XSS #Hacker101 #BugBounty #EthicalHacking #WebSecurity Like Comment Share Copy LinkedIn Facebook To view or add a comment, sign in 1,853 followers 184 Posts View Profile Follow Explore content categories Career Productivity Finance Soft Skills & Emotional Intelligence Project Management Education Technology Leadership Ecommerce User Experience Show more Show less Sign in to view more content Create your free account or sign in to continue your search Email or phone Password Show Forgot password? Sign in Sign in with Email or New to LinkedIn? Join now By clicking Continue to join or sign in, you agree to LinkedIn’s User Agreement Privacy Policy , and Cookie Policy



[... reached 15360 byte limit, 2 fragments remaining ...]

## Search Result Snippets (10 results)

1. **GitHub - terjanq/same-origin-xss: Same Origin XSS challenge · GitHub**
   URL: https://github.com/terjanq/same-origin-xss
   Snippet: BranchesTags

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

The challenge consisted of two components: [...] ## The solution

One could notice that the identifier was stored in a user's session and the session cookie was set to Lax. To solve the challenge the intended way was to bypass the following check `e.origin !== window.origin`. When `//example.org` is embeded into a sandboxed iframe, then the page's origin will be `null`, i.e. `window.origin === 'null'`. So just by embedding the iframe via [...] 1. Text input for HTML notes.
2. Rendered HTML page from textarea, rendered inside an iframe.

The embedded iframe was within the same origin, but data sent to it was sanitized by DOMPurify.

## The idea

The idea for the challenge was rather simple:

1. Bypass the below snippet included inside iframe.

2. **CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub**
   URL: https://github.com/Sudistark/CTF-Writeups/blob/main/Flatt-Security-XSS-Challenge/solutions.md
   Snippet: setTimeout('document.forms.submit()', 3000) setTimeout('document.forms.submit()', 6000) setTimeout('frames.location.href=" 4000)script> script> [...] get 'id' '' 0 if draft_id in drafts escaped = html escape drafts draft_id self send_response 200 self send_data self content_type_text bytes escaped'utf-8' else self send_response 200 self send_data self content_type_text b'' else self send_response 404 self send_data self content_type_text bytes 'Path %s not found' % self path'utf-8' def do_POST self content_length = int self headers get'Content-Length' if content_length> 100 self send_response 413 self send_data self content_type_text b'Post [...] The server allows us to send POST request to any path, so we can make a POST request to the  endpoint with the smuggled request in the body which should contain the xss payload. Now when the same form is submitted two times, the next time a request to the /api/drafts?id=ba6c79a8-aafb-458d-8ee9-108c11ae86d4 endpoint is made the response for this will be of the smuggled request which is nothing but the 404 page containing the xss payload.

3. **GitHub - terjanq/XSS-Challenge-Solutions: This repository is an interactive collection of my solutions to various XSS challenges. · GitHub**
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

4. **sofiaaberegg/XSS-Challenge-Solutions: A repository for ...**
   URL: https://github.com/sofiaaberegg/XSS-Challenge-Solutions
   Snippet: A repository for solutions to various XSS CTF challenges - sofiaaberegg/XSS-Challenge-Solutions.

5. **DOM Clobbering, CSPP (axios) and XSS - Unintended Solutions to January '24 Challenge**
   URL: https://www.youtube.com/watch?v=sqlI-Tm-Bpg
   Snippet: [13:12] this vulnerable code we've got to meet a couple of conditions the first one is this condition here it says if the repo owner isn't set it's going to return and
[13:21] then none of this code will be executed the second condition is right here so if the rep. homepage isn't set and it doesn't start with http s then this
[13:29] section of code won't be executed so we need to meet both of these conditions before we can actually get to this so back to the challenge page let me open [...] # DOM Clobbering, CSPP (axios) and XSS - Unintended Solutions to January '24 Challenge
## Channel: Intigriti
36.4K subscribers
64 likes

### Description
1,765 views
Posted: 2024-01-31
🏆 The official writeup for the January '24 Challenge, which involves DOM Clobbering, Client-side Prototype Pollution (CSPP) in axios (FormDataToJSON), and XSS. We received 37 valid submissions (and 8 awesome writeups), none of which were intended! In this video, we'll breakdown those solutions 🧠 [...] Full blog/writeup: 
Follow Kévin - Mizu:   / kevin_mizu  
Solve the challenge: 

🧑💻 Sign up and start hacking right now - 

🐱💻 Can't get enough of these challenges? - 

👾 Join our Discord - 

🎙️ This show is hosted by   / _cryptocat   (  ‪@_CryptoCat‬  ) &   / intigriti  

👕 Do you want some Intigriti Swag? Check out

6. **ctf-solutions · GitHub Topics · GitHub**
   URL: https://github.com/topics/ctf-solutions?o=desc&s=updated
   Snippet: xss rsa cybersecurity ctf-writeups ctf writeups rsa-cryptography writeup ctf-solutions ctf-challenges microtik ssti cybersec cybersecurity-projects csp-bypass

 Updated Dec 08, 2026

### Wirayabovorn007 / ctf-writeups

Star  0

A collection of CTF writeups covering challenges, techniques, and solutions across categories like web, crypto, pwn, reverse engineering, forensics, and more.

cybersecurity ctf-writeups ctf ctf-solutions cybersecurity-education

 Updated Dec 08, 2026 [...] education school cybersecurity ctf ctf-platform ctf-solutions ctf-platforms floatctf

 Updated Dec 08, 2026
 Rust

### Naendratama / Write-Up-CTF

Star  0

Isinya WU CTF

ctf-writeups ctf ctf-solutions ctf-challenges ctf-writeup

 Updated Dec 08, 2026

### Frankishtien / Challenges-writeups-CTFS

Star  0

A repository for all the THM & HTB challenges , ctfs and challenges form other platforms that I've solved! #tryhackme\_writeup #hackthebox\_writeup [...] challenge cybersecurity ctf-writeups ctf writeups walkthrough ctf-solutions ctf-challenges rooms htb thm cybertalents hackthebox-writeups tryhackme cybertalent tryhackme-writeups cybertalents-writeup

 Updated Dec 08, 2026
 Python

### schnehowebking / NeuroCTF

Star  3

Intelligent CTF automation framework that analyzes data, chains decoding attacks, and discovers flags automatically.

reverse-engineering cybersecurity ctf ctf-tools ctf-solutions cybersecurity-tools ctf-solution

7. **DivyanshuProjects/CTF-Writeups | Divyanshu Kumar**
   URL: https://www.linkedin.com/posts/divyanshu-kumar-883816206_github-divyanshuprojectsctf-writeups-activity-7296761987462504448-l-WR
   Snippet: XSS Playground Write-up (Hacker101 CTF) I recently solved the XSS Playground challenge from Hacker101 CTF, and I've documented the entire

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

Bad Reception — one leading digit past a validator, stored XSS in the moderation bot, exfiltrating an admin-only TV channel. Intigriti August 2026 write-up. [...] ctf-writeups espanol ctf-challenges hackthebox tryhackme cybersecuritylabs

 Updated Dec 08, 2026
 HTML

### apuromafo / ctf

Star  6

Space for writeups and writes for CTF Note: no siempre todos son de mi autoría, es fin documentativo.

cybersecurity ctf-writeups pentesting ctf writeups red-team ctf-tools ctf-solutions ctf-challenges

 Updated Dec 08, 2026
 HTML

### DarthWakamiya / ctf-writeup

Star  0 [...] Star  0

Bilingual writeup for OverTheWire Natas (35 levels). Step-by-step solutions, vulnerability analysis, defense strategies, and code examples. Features neon UI, terminal simulation, and progress tracking. Perfect for web security learning.

security cybersecurity ctf-writeups sql-injection web-security ctf writeups walkthrough xxe command-injection ctf-challenges overthewire bilingual xxe-injection natas cybersecurity-education overthewire-natas overthewire-writeup bilingual-website

9. **xss-attacks · GitHub Topics**
   URL: https://github.com/topics/xss-attacks?o=asc&s=forks
   Snippet: Moreover authentication and authorization for users is implemented. The web-application is also secured against SQL Injection and Cross-Site Scripting attacks.

10. **ctf-writeups · GitHub Topics · GitHub**
   URL: https://github.com/topics/ctf-writeups
   Snippet: ### Adamkadaban / CTFs

CTF Cheat Sheet + Writeups / Files for some of the Security CTFs that I've done

### Ignitetechnologies / CTF-Difficulty

This cheasheet is aimed at the CTF Players and Beginners to help them sort the CTF Challenges on the basis of Difficulties.

### susers / Writeups

国内各大CTF赛题及writeup整理

### perfectblue / ctf-writeups

Perfect Blue's CTF Writeups

### Dvd848 / CTFs

Writeups for various CTFs

### The-Viper-One / Pentest-Everything [...] ### ProbiusOfficial / CTFtools-wiki

【Hello CTF】录常用 / 优秀 的CTF工具项目及其文档,一个对各阶段CTFer都很友好的工具仓库,让所有的工具都发挥作用！

### testert1ng / hacker101-ctf

Hacker101 CTF Writeup

### USTC-Hackergame / hackergame2021-writeups

Hackergame 2021 的官方与非官方题解

### bash-c / pwn\_repo

To store some CTF\_pwn\_bins and exploits for self-practice

### l4wio / CTF-challenges-by-me

Pwnable|Web Security|Cryptography CTF-style challenges

### david942j / ctf-writeups

Collection of scripts and writeups [...] ### Dest1ny-Sec / Des-CTF-Knowledge

2026最新CTF知识库：12大Web漏洞深度文章+1156篇历年大赛WP+50+脚本+Payload速查 +AI/RAG离线在线知识库

### thezakman / CTF-Heaven

💻 CTF Heaven

### N4NU / Reversing-Challenges-List

CTF Reversing Challenges List

## Add this topic to your repo

To associate your repository with the
ctf-writeups
topic, visit your repo's landing page and select "manage topics."

Learn more

## Footer

### Footer navigation


``````````

## STDERR

(empty)
