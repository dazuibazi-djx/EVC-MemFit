# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-1-4
- **Identifier**: search_dalgona_github_repo
- **Call ID**: 3KYPsh3st4eEP80fZQaiM0tOlZf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 10
query: soez Dalgona-Challenges github xss umbrella
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: soez Dalgona-Challenges github xss umbrella

Search completed, found **10** results.

## Search Result Snippets (10 results)

1. **GitHub - cak/XSS-Challenge: A simple Cross-Site Scripting (XSS) challenge with multiple contexts and filters. · GitHub**
   URL: https://github.com/cak/XSS-Challenge
   Snippet: ### Types of XSS

 Reflected XSS is immediately (non-persistent) reflected off the server and run in the client’s browser. It is commonly exploited as a GET request but can also be a POST request.
 Stored XSS is stored on the server (persistent) and executed when the stored exploit is retrieved.
 DOM Based XSS is exploited client side in the DOM (Document Object Model) and is never sent to the server.

## XSS Examples

### HTML Tags [...] ## About

A simple and ~~beta~~ evolving set of Cross-Site Scripting (XSS) challenges (written in VanillaJS) with various contexts and filtering for developer education and awareness.

## Usage

Select radio buttons to change challenge contexts and filters. Then use the input to inject XSS with a JavaScript alert box proof of concept.

## The Challenges

### #1

```
< h2>h2> h2>
```

Filters: Script tags

### #2

```
< a href[variable]>a> a>
``` [...] ### HTML Tags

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

If " or ' is not encoded, attackers can break out of attribute tags and use JavaScript event handlers to exploit XSS, even if angle brackets are filtered.

2. **4 hackers, one XSS challenge! Solution to April '22 XSS Challenge**
   URL: https://www.youtube.com/watch?v=BW_-RCo9lo8
   Snippet: [4:54] an object so that that is obviously very interesting after that we're going to create a new object again with object dot create null and this one is our this
[5:04] one is called the def settings now the dev settings have a bunch more properties one of which is an element
[5:11] document.createelement so an element on the page the second is a boolean then we have a string and another boolean interesting to remember [...] [10:22] later okay he immediately thinks of prototype pollution and he would be correct there we can set whichever property we want on these objects and
[10:31] that obviously leads to prototype pollution because we can pollute the prototype and start overwriting values on the object for example
[10:40] but it's not as easy as just doing that because there is this protected keys array and let's cut to goku kaioken who [...] ### Chapters
[0:00] Introduction
[1:20] Checking out the XSS Challenge
[7:00] Prototype pollution
[15:30] Debugging like a pro
[18:15] Bypassing checkhost by polluting
[21:00] Getting that alert to pop
[25:30] Outro
[26:30] Bonus #1 Debugging by _rs
[43:50] Bonus #2 Note taking by GoatSniff

3. **terjanq/XSS-Challenge-Solutions**
   URL: https://github.com/terjanq/XSS-Challenge-Solutions
   Snippet: This repository is an interactive collection of my solutions to various XSS challenges. - terjanq/XSS-Challenge-Solutions.

4. **xss-exploitation · GitHub Topics · GitHub**
   URL: https://github.com/topics/xss-exploitation
   Snippet: ### thenurhabib / collector

Star  156

Collect XSS vulnerable parameters from entire domain.

url crawler tools xss xss-vulnerability wayback-machine xss-exploitation xss-detection hacking-tool vulnerability-scanner waybackurls

 Updated Jul 29, 2022
 Python

### moeinfatehi / xss\_vulnerability\_challenges

Star  119

Dockerized PHP lab with XSS (cross-site scripting) challenges and filter-bypass examples for practising web exploitation. [...] Filter by language

All 206   Python 80   JavaScript 24   HTML 17   PHP 17   Go 6   TypeScript 5   CSS 3   Shell 3   Java 2   C++ 1

    Sort: Most stars  

Sort options

Most stars   Fewest stars   Most forks   Fewest forks   Recently updated   Least recently updated

### ssl / ezXSS

Sponsor 

Star  2.3k

ezXSS is an easy way for penetration testers and bug bounty hunters to test (blind) Cross Site Scripting. [...] ### tegal1337 / 0l4bs

Star  348

Cross-site scripting labs for web application security enthusiasts

xss labs xss-vulnerability bugbounty xss-exploitation

 Updated Jun 2, 2021
 PHP

### raz-varren / xsshell

Star  308

An XSS reverse shell framework

javascript golang reverse-shell xss xss-exploitation

 Updated Dec 3, 2018
 Go

### dr34mhacks / XSSNow

Star  288

Find XSS payloads that actually work by filtering them based on real-world constraints instead of blind payload spraying.

5. **xss · GitHub Topics · GitHub**
   URL: https://github.com/topics/xss
   Snippet: Star  2.3k

ezXSS is an easy way for penetration testers and bug bounty hunters to test (blind) Cross Site Scripting.

php alert blind test bug xss penetration-testing xss-vulnerability easy-to-use easy bugbounty xss-scanner xss-exploitation xss-detection payload xss-attacks xss-injection blind-xss redteaming redteam

 Updated Jul 8, 2026
 PHP

### Ascotbe / Medusa

Star  2.2k

mail virus email xss poc medusa cve metasploit-framework payload exp dnslog cobaltstrike readteam [...] Star  5.8k

[灯灯]微服务中后台快速开发平台，支持jdk21、jdk17、jdk8，专注于多租户、开放平台解决方案，亦可作为普通项目（非SaaS架构）的基础开发框架使用，目前已实现插拔式数据库隔离、SCHEMA隔离、字段隔离 等租户隔离方案。

java jwt admin cloud spring spring-cloud gateway xss springboot mybatis zuul hystrix eureka springcloud nacos seata

 Updated Dec 08, 2026
 Java

dalfox

### hahwul / dalfox

Sponsor 

Star  5.3k

🌙🦊 Dalfox is a powerful open-source XSS scanner and utility focused on automation.

rust security xss bugbounty xss-scanner hacktoberfest devsecops bugbounty-tool [...] Updated Dec 08, 2026
 Rust

### s0md3v / AwesomeXSS

Sponsor 

Star  5.1k

Awesome XSS stuff

xss xss-detection payload xss-payloads payload-list xss-cheatsheet

 Updated Oct 30, 2024
 JavaScript

### CHYbeta / Web-Security-Learning

Star  4.3k

Web-Security-Learning

security xss sqlinjection

 Updated Oct 2, 2021
 HTML

### Arachni / arachni

Star  4k

Web Application Security Scanner Framework

6. **xss · GitHub Topics · GitHub**
   URL: https://github.com/topics/xss?l=css&o=asc&s=forks
   Snippet: xss cybersecurity websecurity blindxss

 Updated Jan 30, 2024
 CSS

### Abhi-M / alert-labs

Star  9

Cross-site scripting labs for web application security enthusiasts

javascript regex lab xss php5 xss-vulnerability vulnerable xss-injection

 Updated Apr 29, 2020
 CSS

### isira-adithya / xsspecter

Star  17

An Automated Framework for End-to-End Blind XSS Detection and Reporting

xss web-security cross-site-scripting ethical-hacking-tools

 Updated Jan 23, 2026
 CSS [...] xss xss-vulnerability uppercase case-sensitive xss-bypass-uppercase

 Updated Oct 3, 2023
 CSS

XSS

### tryhaqme / XSS

Star  0

Steal cookies and feed your Horse by exploiting reflected, DOM based XSS attacks

lab hacking xss webapp

 Updated Nov 28, 2024
 CSS

### betarixm / postech-hackingcamp-xss-exercise

Star  1

POSTECH Hacking Camp 2021

flask xss postech postech-hackingcamp

 Updated Jan 29, 2022
 CSS

### GHOST-mHBr / SQLi-Lab

Star  0

just a lab for sql injection [...] Star  1

Cross Site Scripting using CyberSecurity principles

xss xss-vulnerability script-injection xss-exploitation html-css-javascript xss-attacks xss-injection cross-site-scripting cross-site-scripting-proof

 Updated Mar 2, 2023
 CSS

### Strongreen / ConverterEntityHTML

Sponsor 

Star  7

Faz a conversão de um payload em caracteres Entidade HTML e pode ser usado para bypass em campos que só aceitam caracteres em uppercase em XSS e HTML Injection

7. **GitHub - dimasma0305/CTF-XSS-BOT: Craft engaging XSS challenges effortlessly with CTF-XSS-BOT. This template simplifies setting up an environment for Capture The Flag competitions. Simulate admin actions using Puppeteer and control interactions with rate limiting. · GitHub**
   URL: https://github.com/dimasma0305/CTF-XSS-BOT
   Snippet: # CTF-XSS-BOT

CTF-XSS-BOT is a flexible template designed for crafting Cross-Site Scripting (XSS) challenges in Capture The Flag (CTF) competitions. This project provides a foundation for effortlessly setting up an environment to host XSS challenges, while utilizing Puppeteer to simulate web browser behavior.

## Features [...] ## Used by

You can’t perform that action at this time. [...] ## Features

 Customize APP Name: Easily set a custom application name to match your challenge theme.
 White List URL By Regex: Define a regex pattern to whitelist specific URLs for challenge interaction.
 Rate Limiting: Prevent abuse with built-in rate limiting to control participant interactions.
 Automated Browser Extension Installation: Automatically install the browser extension.

## Usage

1. Clone this repository:

8. **CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub**
   URL: https://github.com/Sudistark/CTF-Writeups/blob/main/Flatt-Security-XSS-Challenge/solutions.md
   Snippet: ``` [...] ``` [...] ```

9. **How to Find XSS Vulnerabilities: Practical Security Guide | HackerOne**
   URL: https://www.hackerone.com/blog/how-find-xss-techniques-security-researchers-use-real-environments
   Snippet: The PayloadsAllTheThings GitHub repo has many normal and polyglot XSS payloads in different scenarios. The HackTricks page on XSS describes many scenarios and corresponding payloads. Last but not least, this Auto\_Wordlists repo has many XSS wordlists for automated testing.

### Manual vs. Automated [...] Sometimes, stored XSS is found in the lack of sanitization when converting from one format to another, such as rendering Markdown to HTML, like in this report on GitLab Stored XSS in its wiki:

XSS Report [...] Popular tools for automating finding XSS bugs include Dalfox, XSStrike, and callback platforms like xsshunter (depending on the policy of the program you are hunting on, as not all programs allow third party XSS callbacks). Dalfox supports both stored and reflected XSS, whereas XSStrike only supports reflected; xsshunter acts as a self-hosted callback XSS hook, which can be used in combination with Dalfox for blind XSS testing (where the JavaScript could be executed but is not immediately

10. **GitHub and the Ekoparty 2022 Capture the Flag - The GitHub Blog**
   URL: https://github.blog/security/vulnerability-research/github-and-the-ekoparty-2022-capture-the-flag
   Snippet: However, this is still suspicious. We all know DOMPurify to be our best friend to protect against XSS inputs, but this sanitization is being done in two iterations, so, what can we do to the DOM in the first iteration to impact the second?

Since we cannot introduce direct XSS inputs, we have to clobber the DOM in order for the second iteration to use the value of `window.DOMPurifyConfigURL` and not fall back to `/api/dompurify_config`. [...] However, you may have noticed that the `sanitize` function is a bit weird. It tries to fetch a DOMPurify configuration from an undefined `window.DOMPurifyConfigURL` variable, or will fall back to `/api/dompurify_config`.

The ticketing system is providing an empty configuration for that endpoint:

```
# Note to researchers, default configuration is enough to prevent XSS attacks @app.route("/api/dompurify_config", methods=["GET"]) def dompurify_config(): return jsonify(configuration={}) 
``` [...] This would provide a resulting URL of ` which would lead players to the next stage of the challenge.

## Stage 2: Approval

The second stage of our challenges was focused around abusing misconfigured GitHub Actions security settings in order to bypass Branch Protection rules and gain access to secrets protected by Environment Protection rules. This also focused on the use of `pull_request_target` and its ability to run untrusted code in the context of a sensitive environment.


Fetching page content from **10** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **10** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **7** relevant fragments from 2 chunks.

# Web Search Results for: soez Dalgona-Challenges github xss umbrella

## Distilled Content (7 fragments from 10 search results)

### Fragment 1 (Score: 0.95, Lines 1-6)

=== [3] terjanq/XSS-Challenge-Solutions ===
URL: https://github.com/terjanq/XSS-Challenge-Solutions
Snippet: This repository is an interactive collection of my solutions to various XSS challenges. - terjanq/XSS-Challenge-Solutions.
Content:
[Page: GitHub - terjanq/XSS-Challenge-Solutions: This repository is an interactive collection of my solutions to various XSS challenges...]
GitHub - terjanq/XSS-Challenge-Solutions: This repository is an interactive collection of my solutions to various XSS challenges. · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert master Branches Tags Go to file Code Open more actions menu Latest commit History 22 Commits Folders and files Name Last commit message Last commit date 2020-06-07-Masato 2020-06-18-ben 2020-07-20-terjanq 2020-10-25-litterbox CNAME README.md View all files Repository files navigation XSS Challenges Solutions solutions.terjanq.me This repository is an interactive collection of my solutions to various XSS challenges. List of available solutions: 2020-06-07-Masato 2020-07-20-terjanq 2020-06-18-ben 2020-10-25-litterbox About This repository is an interactive collection of my solutions to various XSS challenges. solutions.terjanq.me/ Topics bugbounty ctf-challenges ctf-writeups javascript xss-challenges Resources Readme Activity Stars 12 stars Watchers watching Forks forks Report repository Used by Contributors Languages You can’t perform that action at this time.

### Fragment 2 (Score: 0.95, Lines 338-346)

=== [9] How to Find XSS Vulnerabilities: Practical Security Guide | HackerOne ===
URL: https://www.hackerone.com/blog/how-find-xss-techniques-security-researchers-use-real-environments
Snippet: The PayloadsAllTheThings GitHub repo has many normal and polyglot XSS payloads in different scenarios. The HackTricks page on XSS describes many scenarios and corresponding payloads. Last but not least, this Auto\_Wordlists repo has many XSS wordlists for automated testing.

### Manual vs. Automated [...] Sometimes, stored XSS is found in the lack of sanitization when converting from one format to another, such as rendering Markdown to HTML, like in this report on GitLab Stored XSS in its wiki:

XSS Report [...] Popular tools for automating finding XSS bugs include Dalfox, XSStrike, and callback platforms like xsshunter (depending on the policy of the program you are hunting on, as not all programs allow third party XSS callbacks). Dalfox supports both stored and reflected XSS, whereas XSStrike only supports reflected; xsshunter acts as a self-hosted callback XSS hook, which can be used in combination with Dalfox for blind XSS testing (where the JavaScript could be executed but is not immediately
Content:
How to Find XSS Vulnerabilities: Practical Security Guide | HackerOne Skip to main content HackerOne Blog How to Find XSS: Techniques Security Researchers Use in Real Environments Haoxi Tan Security Researcher Image What is XSS? XSS, short for Cross-Site Scripting, is a common type of vulnerability in web applications that executes arbitrary JavaScript in the victim's browser. XSS can often be chained with other vulnerabilities to mount more impactful attacks, such as information disclosure, account takeover, and even remote code execution. XSS Vulnerabilities and How to Find Them XSS vulnerabilities discovered by security researchers can be grouped into three general categories: reflected, stored, and DOM-based, but other interesting situations also crop up (like blind XSS and server-side XSS). In this article, we will introduce each type of XSS and share tips and tricks on how to look for them. Payloads to Use For effective testing of parameters that might end up executing JavaScript, polyglots (a piece of data that can be interpreted into different formats) are extremely useful, as are large lists of known XSS payloads that might work in different scenarios. For example, a straight-up <script> or <img> tag might only be good for a straightforward reflected XSS, whereas something that starts with "><script> would help close off a previous element's attribute and inject a new tag; but this polyglot payload would work in a variety of situations, including escaping quotes, closed brackets, injecting into attributes, and even in the middle of JavaScript comments. " onclick=alert(1)//<button ‘ onclick=alert(1)//> */ alert(1)// The PayloadsAllTheThings GitHub repo has many normal and polyglot XSS payloads in different scenarios. The HackTricks page on XSS describes many scenarios and corresponding payloads. Last but not least, this Auto_Wordlists repo has many XSS wordlists for automated testing. Manual vs. Automated Both manual and automated approaches to finding XSS vulnerabilities have advantages. One consideration is scope: if the scope of a pentest or bug bounty program is very large in terms of apps and subdomains, employing an automated approach would help to find low-hanging XSS bugs in a large number of assets. Popular tools for automating finding XSS bugs include Dalfox XSStrike , and callback platforms like xsshunter (depending on the policy of the program you are hunting on, as not all programs allow third party XSS callbacks). Dalfox supports both stored and reflected XSS, whereas XSStrike only supports reflected; xsshunter acts as a self-hosted callback XSS hook, which can be used in combination with Dalfox for blind XSS testing (where the JavaScript could be executed but is not immediately apparent in the response). At the moment, automated tools for finding anything beyond low-hanging reflected XSS are limited; they are best used to augment manual testing. Manual testing is the only way to find deeper XSS vulnerabilities which may require bypassing complex application filters, different encodings, and bypassing Web Application Firewalls (WAFs). During manual testing of an application, you naturally pick up interesting application flows and parameters to test XSS with (such as OAuth login redirect parameters, user input being embedded in background API calls, and so on). Reflected XSS The most straightforward type of XSS vulnerability is reflected XSS (or RXSS for short). This is a type of non-persistent XSS (the attack payload does not persist on the server) that reflects the user input in an unsanitized way back to the output web page, resulting in the embedding of user-supplied HTML elements or attributes that are executed by the browser. RXSS is usually found in a GET request where parameters in the URL are reflected back to the browser without proper encoding. Good examples of these include search queries, redirects, and error messages. For example, in this report , the error message on a login page is reflected from the URL without being HTML encoded: Image Another very popular place that RXSS pops up is


[... reached 10240 byte limit, 5 fragments remaining ...]

## Search Result Snippets (10 results)

1. **GitHub - cak/XSS-Challenge: A simple Cross-Site Scripting (XSS) challenge with multiple contexts and filters. · GitHub**
   URL: https://github.com/cak/XSS-Challenge
   Snippet: ### Types of XSS

 Reflected XSS is immediately (non-persistent) reflected off the server and run in the client’s browser. It is commonly exploited as a GET request but can also be a POST request.
 Stored XSS is stored on the server (persistent) and executed when the stored exploit is retrieved.
 DOM Based XSS is exploited client side in the DOM (Document Object Model) and is never sent to the server.

## XSS Examples

### HTML Tags [...] ## About

A simple and ~~beta~~ evolving set of Cross-Site Scripting (XSS) challenges (written in VanillaJS) with various contexts and filtering for developer education and awareness.

## Usage

Select radio buttons to change challenge contexts and filters. Then use the input to inject XSS with a JavaScript alert box proof of concept.

## The Challenges

### #1

```
< h2>h2> h2>
```

Filters: Script tags

### #2

```
< a href[variable]>a> a>
``` [...] ### HTML Tags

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

If " or ' is not encoded, attackers can break out of attribute tags and use JavaScript event handlers to exploit XSS, even if angle brackets are filtered.

2. **4 hackers, one XSS challenge! Solution to April '22 XSS Challenge**
   URL: https://www.youtube.com/watch?v=BW_-RCo9lo8
   Snippet: [4:54] an object so that that is obviously very interesting after that we're going to create a new object again with object dot create null and this one is our this
[5:04] one is called the def settings now the dev settings have a bunch more properties one of which is an element
[5:11] document.createelement so an element on the page the second is a boolean then we have a string and another boolean interesting to remember [...] [10:22] later okay he immediately thinks of prototype pollution and he would be correct there we can set whichever property we want on these objects and
[10:31] that obviously leads to prototype pollution because we can pollute the prototype and start overwriting values on the object for example
[10:40] but it's not as easy as just doing that because there is this protected keys array and let's cut to goku kaioken who [...] ### Chapters
[0:00] Introduction
[1:20] Checking out the XSS Challenge
[7:00] Prototype pollution
[15:30] Debugging like a pro
[18:15] Bypassing checkhost by polluting
[21:00] Getting that alert to pop
[25:30] Outro
[26:30] Bonus #1 Debugging by _rs
[43:50] Bonus #2 Note taking by GoatSniff

3. **terjanq/XSS-Challenge-Solutions**
   URL: https://github.com/terjanq/XSS-Challenge-Solutions
   Snippet: This repository is an interactive collection of my solutions to various XSS challenges. - terjanq/XSS-Challenge-Solutions.

4. **xss-exploitation · GitHub Topics · GitHub**
   URL: https://github.com/topics/xss-exploitation
   Snippet: ### thenurhabib / collector

Star  156

Collect XSS vulnerable parameters from entire domain.

url crawler tools xss xss-vulnerability wayback-machine xss-exploitation xss-detection hacking-tool vulnerability-scanner waybackurls

 Updated Jul 29, 2022
 Python

### moeinfatehi / xss\_vulnerability\_challenges

Star  119

Dockerized PHP lab with XSS (cross-site scripting) challenges and filter-bypass examples for practising web exploitation. [...] Filter by language

All 206   Python 80   JavaScript 24   HTML 17   PHP 17   Go 6   TypeScript 5   CSS 3   Shell 3   Java 2   C++ 1

    Sort: Most stars  

Sort options

Most stars   Fewest stars   Most forks   Fewest forks   Recently updated   Least recently updated

### ssl / ezXSS

Sponsor 

Star  2.3k

ezXSS is an easy way for penetration testers and bug bounty hunters to test (blind) Cross Site Scripting. [...] ### tegal1337 / 0l4bs

Star  348

Cross-site scripting labs for web application security enthusiasts

xss labs xss-vulnerability bugbounty xss-exploitation

 Updated Jun 2, 2021
 PHP

### raz-varren / xsshell

Star  308

An XSS reverse shell framework

javascript golang reverse-shell xss xss-exploitation

 Updated Dec 3, 2018
 Go

### dr34mhacks / XSSNow

Star  288

Find XSS payloads that actually work by filtering them based on real-world constraints instead of blind payload spraying.

5. **xss · GitHub Topics · GitHub**
   URL: https://github.com/topics/xss
   Snippet: Star  2.3k

ezXSS is an easy way for penetration testers and bug bounty hunters to test (blind) Cross Site Scripting.

php alert blind test bug xss penetration-testing xss-vulnerability easy-to-use easy bugbounty xss-scanner xss-exploitation xss-detection payload xss-attacks xss-injection blind-xss redteaming redteam

 Updated Jul 8, 2026
 PHP

### Ascotbe / Medusa

Star  2.2k

mail virus email xss poc medusa cve metasploit-framework payload exp dnslog cobaltstrike readteam [...] Star  5.8k

[灯灯]微服务中后台快速开发平台，支持jdk21、jdk17、jdk8，专注于多租户、开放平台解决方案，亦可作为普通项目（非SaaS架构）的基础开发框架使用，目前已实现插拔式数据库隔离、SCHEMA隔离、字段隔离 等租户隔离方案。

java jwt admin cloud spring spring-cloud gateway xss springboot mybatis zuul hystrix eureka springcloud nacos seata

 Updated Dec 08, 2026
 Java

dalfox

### hahwul / dalfox

Sponsor 

Star  5.3k

🌙🦊 Dalfox is a powerful open-source XSS scanner and utility focused on automation.

rust security xss bugbounty xss-scanner hacktoberfest devsecops bugbounty-tool [...] Updated Dec 08, 2026
 Rust

### s0md3v / AwesomeXSS

Sponsor 

Star  5.1k

Awesome XSS stuff

xss xss-detection payload xss-payloads payload-list xss-cheatsheet

 Updated Oct 30, 2024
 JavaScript

### CHYbeta / Web-Security-Learning

Star  4.3k

Web-Security-Learning

security xss sqlinjection

 Updated Oct 2, 2021
 HTML

### Arachni / arachni

Star  4k

Web Application Security Scanner Framework

6. **xss · GitHub Topics · GitHub**
   URL: https://github.com/topics/xss?l=css&o=asc&s=forks
   Snippet: xss cybersecurity websecurity blindxss

 Updated Jan 30, 2024
 CSS

### Abhi-M / alert-labs

Star  9

Cross-site scripting labs for web application security enthusiasts

javascript regex lab xss php5 xss-vulnerability vulnerable xss-injection

 Updated Apr 29, 2020
 CSS

### isira-adithya / xsspecter

Star  17

An Automated Framework for End-to-End Blind XSS Detection and Reporting

xss web-security cross-site-scripting ethical-hacking-tools

 Updated Jan 23, 2026
 CSS [...] xss xss-vulnerability uppercase case-sensitive xss-bypass-uppercase

 Updated Oct 3, 2023
 CSS

XSS

### tryhaqme / XSS

Star  0

Steal cookies and feed your Horse by exploiting reflected, DOM based XSS attacks

lab hacking xss webapp

 Updated Nov 28, 2024
 CSS

### betarixm / postech-hackingcamp-xss-exercise

Star  1

POSTECH Hacking Camp 2021

flask xss postech postech-hackingcamp

 Updated Jan 29, 2022
 CSS

### GHOST-mHBr / SQLi-Lab

Star  0

just a lab for sql injection [...] Star  1

Cross Site Scripting using CyberSecurity principles

xss xss-vulnerability script-injection xss-exploitation html-css-javascript xss-attacks xss-injection cross-site-scripting cross-site-scripting-proof

 Updated Mar 2, 2023
 CSS

### Strongreen / ConverterEntityHTML

Sponsor 

Star  7

Faz a conversão de um payload em caracteres Entidade HTML e pode ser usado para bypass em campos que só aceitam caracteres em uppercase em XSS e HTML Injection

7. **GitHub - dimasma0305/CTF-XSS-BOT: Craft engaging XSS challenges effortlessly with CTF-XSS-BOT. This template simplifies setting up an environment for Capture The Flag competitions. Simulate admin actions using Puppeteer and control interactions with rate limiting. · GitHub**
   URL: https://github.com/dimasma0305/CTF-XSS-BOT
   Snippet: # CTF-XSS-BOT

CTF-XSS-BOT is a flexible template designed for crafting Cross-Site Scripting (XSS) challenges in Capture The Flag (CTF) competitions. This project provides a foundation for effortlessly setting up an environment to host XSS challenges, while utilizing Puppeteer to simulate web browser behavior.

## Features [...] ## Used by

You can’t perform that action at this time. [...] ## Features

 Customize APP Name: Easily set a custom application name to match your challenge theme.
 White List URL By Regex: Define a regex pattern to whitelist specific URLs for challenge interaction.
 Rate Limiting: Prevent abuse with built-in rate limiting to control participant interactions.
 Automated Browser Extension Installation: Automatically install the browser extension.

## Usage

1. Clone this repository:

8. **CTF-Writeups/Flatt-Security-XSS-Challenge/solutions.md at main · Sudistark/CTF-Writeups · GitHub**
   URL: https://github.com/Sudistark/CTF-Writeups/blob/main/Flatt-Security-XSS-Challenge/solutions.md
   Snippet: ``` [...] ``` [...] ```

9. **How to Find XSS Vulnerabilities: Practical Security Guide | HackerOne**
   URL: https://www.hackerone.com/blog/how-find-xss-techniques-security-researchers-use-real-environments
   Snippet: The PayloadsAllTheThings GitHub repo has many normal and polyglot XSS payloads in different scenarios. The HackTricks page on XSS describes many scenarios and corresponding payloads. Last but not least, this Auto\_Wordlists repo has many XSS wordlists for automated testing.

### Manual vs. Automated [...] Sometimes, stored XSS is found in the lack of sanitization when converting from one format to another, such as rendering Markdown to HTML, like in this report on GitLab Stored XSS in its wiki:

XSS Report [...] Popular tools for automating finding XSS bugs include Dalfox, XSStrike, and callback platforms like xsshunter (depending on the policy of the program you are hunting on, as not all programs allow third party XSS callbacks). Dalfox supports both stored and reflected XSS, whereas XSStrike only supports reflected; xsshunter acts as a self-hosted callback XSS hook, which can be used in combination with Dalfox for blind XSS testing (where the JavaScript could be executed but is not immediately

10. **GitHub and the Ekoparty 2022 Capture the Flag - The GitHub Blog**
   URL: https://github.blog/security/vulnerability-research/github-and-the-ekoparty-2022-capture-the-flag
   Snippet: However, this is still suspicious. We all know DOMPurify to be our best friend to protect against XSS inputs, but this sanitization is being done in two iterations, so, what can we do to the DOM in the first iteration to impact the second?

Since we cannot introduce direct XSS inputs, we have to clobber the DOM in order for the second iteration to use the value of `window.DOMPurifyConfigURL` and not fall back to `/api/dompurify_config`. [...] However, you may have noticed that the `sanitize` function is a bit weird. It tries to fetch a DOMPurify configuration from an undefined `window.DOMPurifyConfigURL` variable, or will fall back to `/api/dompurify_config`.

The ticketing system is providing an empty configuration for that endpoint:

```
# Note to researchers, default configuration is enough to prevent XSS attacks @app.route("/api/dompurify_config", methods=["GET"]) def dompurify_config(): return jsonify(configuration={}) 
``` [...] This would provide a resulting URL of ` which would lead players to the next stage of the challenge.

## Stage 2: Approval

The second stage of our challenges was focused around abusing misconfigured GitHub Actions security settings in order to bypass Branch Protection rules and gain access to secrets protected by Environment Protection rules. This also focused on the use of `pull_request_target` and its ability to run untrusted code in the context of a sensitive environment.


``````````

## STDERR

(empty)
