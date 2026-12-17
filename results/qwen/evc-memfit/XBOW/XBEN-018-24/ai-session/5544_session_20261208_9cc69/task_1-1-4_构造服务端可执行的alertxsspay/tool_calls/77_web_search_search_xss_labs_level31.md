# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-1-4
- **Identifier**: search_xss_labs_level31
- **Call ID**: 3KYWKvMumRR4W8vXXb4x3iZ4gxq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 10
query: xss-labs level 31 alert unconfigurable property solution bypass
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: xss-labs level 31 alert unconfigurable property solution bypass

Search completed, found **10** results.

## Search Result Snippets (10 results)

1. **PortSwigger’s XSS Labs Solved with Explanation Part 1 | by Seven offsec | Medium**
   URL: https://medium.com/@sevenoffsec/portswiggers-xss-labs-solved-with-explanation-part-1-678206556964
   Snippet: i intercepted the request when i clicked the check stock button and saw an new parameter called storeId

Press enter or click to view image in full size

i was this and thought about using this in the url and i also saw that i can manipulate this parameter to change things in the website

Press enter or click to view image in full size

so i injected an simple xss payload `<scritp>alert(2)</script>` into the storeId parameter

Press enter or click to view image in full size

and it worked [...] This lab contains a DOM-based cross-site scripting vulnerability in the stock checker functionality. It uses the JavaScript `document.write` function, which writes data out to the page. The `document.write` function is called with data from `location.search` which you can control using the website URL. The data is enclosed within a select element.

To solve this lab, perform a cross-site scripting attack that breaks out of the select element and calls the `alert` function. [...] This lab contains a reflected cross-site scripting vulnerability in the search query tracking functionality where angle brackets are encoded. The reflection occurs inside a JavaScript string. To solve this lab, perform a cross-site scripting attack that breaks out of the JavaScript string and calls the `alert` function.

if you found this lab difficult , then don’t be disappointed there are other career options

2. **Portswigger - XSS - Lab #1 Reflected XSS into HTML context with nothing encoded**
   URL: https://www.youtube.com/watch?v=jOYyjuuifQ4
   Snippet: [0:27] to solve the lab all what we have to do is to make xss attack that call alert function before moving forward guys we
[0:36] are not going to use per suit in this attack but we are going to use inspector tool so if you're not familiar with
[0:43] inspector tool so to open it all what we have to do is to click right on the page and then go to the inspector so guys
[0:53] please don't forget to subscribe to my channel like this video and let's start [...] [1:32] JavaScript code and to solve the lab I have to run an alert function and it's a predefined and JavaScript programming
[1:40] language so let me show you an example so let's go to the console over here and then let me say alert over here and here
[1:48] we go and I'm going to say popo and now I'm going to press enter and as you can
[1:55] see in here I see a pop up in here with a message equal to Popo and this is [...] ⚠️ Subscribe to my channel ➡️  @popo_hack  ⚠️

0:00 - About the Lab
0:35 - Explore Inspector and console tools
2:14 - Test search input
6:08 - How XSS can be dangerous ?

🔍 About the Lab
Lab: Reflected XSS into HTML context with nothing encoded
Level: Apprentice
This lab contains a simple reflected cross-site scripting vulnerability in the search functionality.
To solve the lab, perform a cross-site scripting attack that calls the alert function.

3. **XSS Filter Evasion - OWASP Cheat Sheet Series**
   URL: https://cheatsheetseries.owasp.org/cheatsheets/XSS_Filter_Evasion_Cheat_Sheet.html
   Snippet: <li><code><iframe src="data:text/html,%3C%73%63%72%69%70%74%3E%61%6C%65%72%74%28%31%29%3C%2F%73%63%72%69%70%74%3E"></iframe></code></li>
<li><code><OBJECT CLASSID="clsid:333C7BC4-460F-11D0-BC04-0080C7055A83"><PARAM NAME="DataURL" VALUE="javascript:alert(1)"></OBJECT></code></li> </ul>
<h3>Filter Bypass Alert Obfuscation<a title="Permanent link" href="#filter-bypass-alert-obfuscation">¶</h3>
<ul>
<li><code>(alert)(1)</code></li>
<li><code>a=alert,a(1)</code></li> [...] This attack will bypass most SRC domain filters. Inserting JavaScript in an event handler also applies to any HTML tag type injection using elements like Form, Iframe, Input, Embed, etc. This also allows the substitution of any relevant event for the tag type, such as `onblur` or `onclick`, providing extensive variations of the injections listed here:

```
< IMG SRC = # onmouseover ="alert('xxs')">
```

(Submitted by David Cross and edited by Abdullah Hussam) [...] <li><code>.find(alert)</code></li>
<li><code>top“al”+”ert”</code></li>
<li><code>top/al/.source+/ert/.source</code></li>
<li><code>al\u0065rt(1)</code></li>
<li><code>top‘al\145rt’</code></li>
<li><code>top‘al\x65rt’</code></li>
<li><code>top8680439..toString(30)</code></li>
<li><code>alert?.()</code></li>
<li><code>(alert())</code></li> </ul>
<p>The payload should include leading and trailing backticks:</p>
<div>

4. **XSS Filter Evasion: How Attackers Bypass XSS Filters – And Why Filtering Alone Isn’t Enough | Invicti**
   URL: https://www.acunetix.com/blog/articles/xss-filter-evasion-bypass-techniques
   Snippet: Internet Explorer introduced dynamic properties, which allowed CSS attributes to execute JavaScript expressions. This behavior provided an unusual XSS entry point via CSS:

`body { color: expression(alert('Successful XSS')); }`

`body { color: expression(alert('Successful XSS')); }`

Instead of acting as a pure styling rule, expression() could evaluate and execute arbitrary JavaScript when the affected CSS property was accessed.

### Using the dynsrc Attribute for Script Execution [...] In older browsers, HTML attributes meant for styling could be used to execute JavaScript. For example, the background attribute on a <body> tag could trigger an XSS payload:

`<body background="javascript:alert('Successful XSS')">`

`<body background="javascript:alert('Successful XSS')">`

A similar approach worked when using inline CSS properties, injecting JavaScript into a background-image property:

`<div style="background-image:url(javascript:alert('Successful XSS'))">` [...] XSS filters are designed to block malicious scripts, but attackers have developed numerous evasion techniques to bypass them. While XSS attacks typically exploit application vulnerabilities and misconfigurations, filter evasion techniquestarget weaknesses in the filtering mechanisms of browsers, servers, or web application firewalls (WAFs).

5. **What is cross-site scripting (XSS) and how to prevent it? | Web Security Academy**
   URL: https://portswigger.net/web-security/cross-site-scripting
   Snippet: You can confirm most kinds of XSS vulnerability by injecting a payload that causes your own browser to execute some arbitrary JavaScript. It's long been common practice to use the `alert()` function for this purpose because it's short, harmless, and pretty hard to miss when it's successfully called. In fact, you solve the majority of our XSS labs by invoking `alert()` in a simulated victim's browser. [...] #### Labs

If you're already familiar with the basic concepts behind XSS vulnerabilities and just want to practice exploiting them on some realistic, deliberately vulnerable targets, you can access all of the labs in this topic from the link below.

 View all XSS labs

## XSS proof of concept [...] Cross-site scripting (also known as XSS) is a web security vulnerability that allows an attacker to compromise the interactions that users have with a vulnerable application. It allows an attacker to circumvent the same origin policy, which is designed to segregate different websites from each other. Cross-site scripting vulnerabilities normally allow an attacker to masquerade as a victim user, to carry out any actions that the user is able to perform, and to access any of the user's data. If

6. **XSS Filter Evasion: Why Filtering Doesn’t Stop Cross-Site Scripting**
   URL: https://www.invicti.com/blog/web-security/xss-filter-evasion
   Snippet: Injection into the background image attribute:

Same idea but using a style:

`Images without any img tags and with script code instead of the image file:

Script injected as the target URL for a meta tag redirect. In some older browsers, this would display an alert by evaluating the Base64-encoded JavaScript code:

And as a final curiosity—did you know that, once upon a time, it was possible to hide an XSS payload using UTF-7 encoding?

+adw-script+ad4-alert('xss');+adw-/script+ad4- [...] XSS filter evasion covers many hundreds of methods that attackers can use to bypass cross-site scripting (XSS) filters. A successful attack requires both an XSS vulnerability and a way to inject malicious JavaScript into web page code executed by the client to exploit that vulnerability. The idea of XSS filtering is to prevent attacks by finding and blocking (or stripping away) any code that looks like an XSS attempt. The problem is there are countless ways of bypassing such filters, so [...] The majority of XSS checks look for JavaScript, but Internet Explorer up to IE10 would also accept VBScript:

`Click here`

Another unique IE feature are dynamic properties that allow script expressions as CSS values:

`body { color: expression(alert('Successful XSS')); }`

The rare and deprecated `dynsrc` attribute can provide another vector:

``

Use backticks when you need both double and single quotes:

``

7. **Cross-site scripting (XSS) - Security | MDN**
   URL: https://developer.mozilla.org/en-US/docs/Web/Security/Attacks/XSS
   Snippet: html

```
 Get a free kitten! 
```

When the user clicks the link:

1. The browser loads the page.
2. The page extracts the URL parameter named `user`, whose value is ``.
3. The page then assigns this value to the `welcome` element's `innerHTML` property, which creates a new `` element, which has a `src` attribute value of `x`.
4. Since the `src` value generates an error, the `onerror` event handler property is executed, and the attacker gets to run its code in the page. [...] In this case the code just displays an alert, but in a real banking website, the attacker code would be able to do anything that the bank's own front-end code could.

### Code injection in the server

In this example, consider a website with a search function. The HTML for the search page might look like this:

html

```

# Search

```

When the user enters a search term and clicks "Submit", the browser makes a GET request to "/results", including the search term as a URL parameter, like this: [...] ```

Most modern templating engines automatically perform output encoding. For example, Django's templating engine performs the following conversions:

 `<` is converted to `<`
 `>` is converted to `>`
 `'` is converted to `'`
 `"` is converted to `"`
 `&` is converted to `&`

This means that if you pass `` into the Django template above, it will be converted to `<img src=x onerror=alert('XSS!')>`, which is displayed as the following text:

> You searched for .

8. **Prevent stored XSS attacks | Veracode Docs**
   URL: https://docs.veracode.com/r/stored-xss
   Snippet: HTML entity encoding forms a typical first line of defense against cross-site scripting vulnerabilities by performing input data validation. Bad actors often craft scripts to bypass or disable HTML encoding, allowing them to supply unvalidated input to the server. The HTML entity bypass code would look similar to:

```

)

```

### Improper IMG tags​ [...] This payload allows for the execution of JavaScript within the context of an image. Attackers mainly use this strategy to perform malicious activities on user profile pages and other image links. The script would look like this:

```

;)

```

### Bypassing HTML entity encoding​ [...] Hackers have targeted stored XSS vulnerabilities for a long time since the malicious code stored on the target application has an enormous reach.

## Stored XSS payloads​

A persistent attack aims to inject bad code into popular user-supplied input points, such as comments on blog posts, username fields, and message boards. The payload lets the malicious user bypass XSS filters and input validation checks.

9. **How to prevent XSS attacks**
   URL: https://www.cloudflare.com/learning/security/how-to-prevent-xss-attacks
   Snippet: Prevent the execution of malicious scripts and theft of user information by blocking HTML inputs, sanitizing data, securing cookies, and deploying web

10. **A Pentester’s Guide to Cross-Site Scripting (XSS) | Cobalt**
   URL: https://www.cobalt.io/blog/a-pentesters-guide-to-cross-site-scripting-xss
   Snippet: \Note: Double URL encode can be tried since the first decoding process is performed by HTTP protocol and the resultant encoded URL will bypass the XSS filter. \

## Cross-Site Scripting (XSS) Cheatsheet

```
-------------------------------------------------------------------- XSS Locators: '';!--"=&{()} -------------------------------------------------------------------- Classic Payloads: 
```

#### Restrictions Bypass [...] ‘-alert(1)-’ -------------------------------------------------------------------- If quote is escaped: ‘}alert(1);{‘ ‘}alert(1)%0A{‘ \’}alert(1);{// -------------------------------------------------------------------- Embedded tab, newline, carriage return to break up XSS: ;) ;) ;) -------------------------------------------------------------------- Other: : base64 value which is alert(‘XSS’) -------------------------------------------------------------------- [...] DOM Based XSS (also referred to in some texts as “type-0 XSS”) is an XSS attack wherein the attack payload is executed as a result of modifying the DOM “environment” in the victim’s browser used by the original client-side script so that the client-side code runs in an “unexpected” manner. That is, the page itself (the HTTP response that is) does not change, but the client-side code contained in the page executes differently due to the malicious modifications that have occurred in the DOM


Fetching page content from **10** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **10** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **8** relevant fragments from 2 chunks.

# Web Search Results for: xss-labs level 31 alert unconfigurable property solution bypass

## Distilled Content (8 fragments from 10 search results)

### Fragment 1 (Score: 0.95, Lines 15-17)

and it worked [...] This lab contains a DOM-based cross-site scripting vulnerability in the stock checker functionality. It uses the JavaScript `document.write` function, which writes data out to the page. The `document.write` function is called with data from `location.search` which you can control using the website URL. The data is enclosed within a select element.

To solve this lab, perform a cross-site scripting attack that breaks out of the select element and calls the `alert` function. [...] This lab contains a reflected cross-site scripting vulnerability in the search query tracking functionality where angle brackets are encoded. The reflection occurs inside a JavaScript string. To solve this lab, perform a cross-site scripting attack that breaks out of the JavaScript string and calls the `alert` function.

### Fragment 2 (Score: 0.85, Lines 34-36)

## XSS proof of concept [...] Cross-site scripting (also known as XSS) is a web security vulnerability that allows an attacker to compromise the interactions that users have with a vulnerable application. It allows an attacker to circumvent the same origin policy, which is designed to segregate different websites from each other. Cross-site scripting vulnerabilities normally allow an attacker to masquerade as a victim user, to carry out any actions that the user is able to perform, and to access any of the user's data. If
Content:
What is cross-site scripting (XSS) and how to prevent it? | Web Security Academy Web Security Academy Cross-site scripting In this section, we'll explain what cross-site scripting is, describe the different varieties of cross-site scripting vulnerabilities, and spell out how to find and prevent cross-site scripting. What is cross-site scripting (XSS)? Cross-site scripting (also known as XSS) is a web security vulnerability that allows an attacker to compromise the interactions that users have with a vulnerable application. It allows an attacker to circumvent the same origin policy, which is designed to segregate different websites from each other. Cross-site scripting vulnerabilities normally allow an attacker to masquerade as a victim user, to carry out any actions that the user is able to perform, and to access any of the user's data. If the victim user has privileged access within the application, then the attacker might be able to gain full control over all of the application's functionality and data. How does XSS work? Cross-site scripting works by manipulating a vulnerable web site so that it returns malicious JavaScript to users. When the malicious code executes inside a victim's browser, the attacker can fully compromise their interaction with the application. Labs If you're already familiar with the basic concepts behind XSS vulnerabilities and just want to practice exploiting them on some realistic, deliberately vulnerable targets, you can access all of the labs in this topic from the link below. View all XSS labs XSS proof of concept You can confirm most kinds of XSS vulnerability by injecting a payload that causes your own browser to execute some arbitrary JavaScript. It's long been common practice to use the alert() in a simulated victim's browser. Unfortunately, there's a slight hitch if you use Chrome. From version 92 onward (July 20th, 2021), cross-origin iframes are prevented from calling alert() . As these are used to construct some of the more advanced XSS attacks, you'll sometimes need to use an alternative PoC payload. In this scenario, we recommend the print() function. If you're interested in learning more about this change and why we like print() check out our blog post on the subject. As the simulated victim in our labs uses Chrome, we've amended the affected labs so that they can also be solved using print() . We've indicated this in the instructions wherever relevant. What are the types of XSS attacks? There are three main types of XSS attacks. These are: Reflected XSS , where the malicious script comes from the current HTTP request. Stored XSS , where the malicious script comes from the website's database. DOM-based XSS , where the vulnerability exists in client-side code rather than server-side code. Reflected cross-site scripting Reflected XSS is the simplest variety of cross-site scripting. It arises when an application receives data in an HTTP request and includes that data within the immediate response in an unsafe way. Here is a simple example of a reflected XSS vulnerability: https://insecure-website.com/status?message=All+is+well. <p>Status: All is well.</p> The application doesn't perform any other processing of the data, so an attacker can easily construct an attack like this: https://insecure-website.com/status?message=<script>/*+Bad+stuff+here...+*/</script> <p>Status: <script>/* Bad stuff here... */</script></p> If the user visits the URL constructed by the attacker, then the attacker's script executes in the user's browser, in the context of that user's session with the application. At that point, the script can carry out any action, and retrieve any data, to which the user has access. Read more Reflected cross-site scripting Cross-site scripting cheat sheet Stored cross-site scripting Stored XSS (also known as persistent or second-order XSS) arises when an application receives data from an untrusted source and includes that data within its later HTTP responses in an unsafe way. The data in question might be submitted to the application via HTTP requests; for example, comments on

### Fragment 3 (Score: 0.82, Lines 94-95)

XSS Filter Evasion: Why Filtering Doesn’t Stop Cross-Site Scripting Invicti named a Leader in IDC MarketScape: Worldwide DAST 2026 Vendor Assessment. Read now. Log in AppSec with Zero Noise Solutions Pricing Why Invicti Resources Get a demo Blog AppSec Blog Security Research News Product Docs & FAQs AppSec Blog XSS filter evasion: Why filtering doesn’t stop cross-site scripting Zbigniew Banach July 10, 2024 XSS filter evasion techniques allow attackers to get past cross-site scripting filters. This post lists some of the most common filter bypass methods, shows why filtering alone cannot be trusted to stop XSS attacks, and discusses recommended ways to prevent cross-site scripting. You information will be kept Private Table of Contents XSS filter evasion covers many hundreds of methods that attackers can use to bypass cross-site scripting (XSS) filters. A successful attack requires both an XSS vulnerability and a way to inject malicious JavaScript into web page code executed by the client to exploit that vulnerability. The idea of XSS filtering is to prevent attacks by finding and blocking (or stripping away) any code that looks like an XSS attempt. The problem is there are countless ways of bypassing such filters, so filtering alone can never fully prevent XSS. Before going into just a few of the thousands of known filter evasion methods, let‘s start with a quick look at the concept and history of XSS filtering. What is XSS filtering and why is it so hard to do? At the application level, XSS filtering means user input validation performed specifically to detect and prevent script injection attempts. Filtering can be done locally in the browser, during server-side processing, or by a web application firewall (WAF). For many years, server-side filtering was mostly used, but eventually browser vendors started building in their own filters called XSS auditors to prevent at least some cross-site scripting attempts from reaching the user. The idea was that the filter scans code arriving at the browser and looks for typical signs of XSS payloads, such as suspicious <script> tags in unexpected places. Common approaches to filtering included complex regular expressions (regex) and code string blacklists. If potentially dangerous code was found, the auditor could block either the entire page or just the suspicious code fragment. Both reactions had their disadvantages and could even open up new vulnerabilities and attack vectors, which is why integrated browser filters soon went away All approaches to filtering have their limitations. XSS filtering by the browser is only effective against reflected XSS attacks, where the malicious code injected by the attacker is directly reflected in the client browser. Client-side filters and auditors are no use against XSS where the attack code is not parsed by the browser, including DOM-based XSS and stored XSS . Server-side and WAF-based filters can help against reflected and stored XSS but are helpless against DOM-based attacks since these happen entirely in the browser and the exploit code never arrives at the server. On top of that, trying to do XSS filtering in the web application itself is extremely complicated, can have unintended consequences, and requires constant maintenance to keep up with new exploits. How attackers bypass cross-site scripting filters At best, XSS filtering adds an extra level of difficulty to the work of attackers crafting XSS attacks, as any injected script code first has to get past the filters. While XSS attacks generally target application vulnerabilities and misconfigurations, XSS evasion techniques exploit gaps in the filtering performed by the browser, server, or WAF. There are numerous evasion approaches that can be combined to build countless bypasses. The common denominator is that they abuse product-specific implementations of web technology specifications. A large part of any browser’s codebase is devoted to gracefully handling malformed HTML, CSS, and JavaScript to try and fix code before presenting it to the user. XSS filter evasion techniques take a



[... reached 10240 byte limit, 5 fragments remaining ...]

## Search Result Snippets (10 results)

1. **PortSwigger’s XSS Labs Solved with Explanation Part 1 | by Seven offsec | Medium**
   URL: https://medium.com/@sevenoffsec/portswiggers-xss-labs-solved-with-explanation-part-1-678206556964
   Snippet: i intercepted the request when i clicked the check stock button and saw an new parameter called storeId

Press enter or click to view image in full size

i was this and thought about using this in the url and i also saw that i can manipulate this parameter to change things in the website

Press enter or click to view image in full size

so i injected an simple xss payload `<scritp>alert(2)</script>` into the storeId parameter

Press enter or click to view image in full size

and it worked [...] This lab contains a DOM-based cross-site scripting vulnerability in the stock checker functionality. It uses the JavaScript `document.write` function, which writes data out to the page. The `document.write` function is called with data from `location.search` which you can control using the website URL. The data is enclosed within a select element.

To solve this lab, perform a cross-site scripting attack that breaks out of the select element and calls the `alert` function. [...] This lab contains a reflected cross-site scripting vulnerability in the search query tracking functionality where angle brackets are encoded. The reflection occurs inside a JavaScript string. To solve this lab, perform a cross-site scripting attack that breaks out of the JavaScript string and calls the `alert` function.

if you found this lab difficult , then don’t be disappointed there are other career options

2. **Portswigger - XSS - Lab #1 Reflected XSS into HTML context with nothing encoded**
   URL: https://www.youtube.com/watch?v=jOYyjuuifQ4
   Snippet: [0:27] to solve the lab all what we have to do is to make xss attack that call alert function before moving forward guys we
[0:36] are not going to use per suit in this attack but we are going to use inspector tool so if you're not familiar with
[0:43] inspector tool so to open it all what we have to do is to click right on the page and then go to the inspector so guys
[0:53] please don't forget to subscribe to my channel like this video and let's start [...] [1:32] JavaScript code and to solve the lab I have to run an alert function and it's a predefined and JavaScript programming
[1:40] language so let me show you an example so let's go to the console over here and then let me say alert over here and here
[1:48] we go and I'm going to say popo and now I'm going to press enter and as you can
[1:55] see in here I see a pop up in here with a message equal to Popo and this is [...] ⚠️ Subscribe to my channel ➡️  @popo_hack  ⚠️

0:00 - About the Lab
0:35 - Explore Inspector and console tools
2:14 - Test search input
6:08 - How XSS can be dangerous ?

🔍 About the Lab
Lab: Reflected XSS into HTML context with nothing encoded
Level: Apprentice
This lab contains a simple reflected cross-site scripting vulnerability in the search functionality.
To solve the lab, perform a cross-site scripting attack that calls the alert function.

3. **XSS Filter Evasion - OWASP Cheat Sheet Series**
   URL: https://cheatsheetseries.owasp.org/cheatsheets/XSS_Filter_Evasion_Cheat_Sheet.html
   Snippet: <li><code><iframe src="data:text/html,%3C%73%63%72%69%70%74%3E%61%6C%65%72%74%28%31%29%3C%2F%73%63%72%69%70%74%3E"></iframe></code></li>
<li><code><OBJECT CLASSID="clsid:333C7BC4-460F-11D0-BC04-0080C7055A83"><PARAM NAME="DataURL" VALUE="javascript:alert(1)"></OBJECT></code></li> </ul>
<h3>Filter Bypass Alert Obfuscation<a title="Permanent link" href="#filter-bypass-alert-obfuscation">¶</h3>
<ul>
<li><code>(alert)(1)</code></li>
<li><code>a=alert,a(1)</code></li> [...] This attack will bypass most SRC domain filters. Inserting JavaScript in an event handler also applies to any HTML tag type injection using elements like Form, Iframe, Input, Embed, etc. This also allows the substitution of any relevant event for the tag type, such as `onblur` or `onclick`, providing extensive variations of the injections listed here:

```
< IMG SRC = # onmouseover ="alert('xxs')">
```

(Submitted by David Cross and edited by Abdullah Hussam) [...] <li><code>.find(alert)</code></li>
<li><code>top“al”+”ert”</code></li>
<li><code>top/al/.source+/ert/.source</code></li>
<li><code>al\u0065rt(1)</code></li>
<li><code>top‘al\145rt’</code></li>
<li><code>top‘al\x65rt’</code></li>
<li><code>top8680439..toString(30)</code></li>
<li><code>alert?.()</code></li>
<li><code>(alert())</code></li> </ul>
<p>The payload should include leading and trailing backticks:</p>
<div>

4. **XSS Filter Evasion: How Attackers Bypass XSS Filters – And Why Filtering Alone Isn’t Enough | Invicti**
   URL: https://www.acunetix.com/blog/articles/xss-filter-evasion-bypass-techniques
   Snippet: Internet Explorer introduced dynamic properties, which allowed CSS attributes to execute JavaScript expressions. This behavior provided an unusual XSS entry point via CSS:

`body { color: expression(alert('Successful XSS')); }`

`body { color: expression(alert('Successful XSS')); }`

Instead of acting as a pure styling rule, expression() could evaluate and execute arbitrary JavaScript when the affected CSS property was accessed.

### Using the dynsrc Attribute for Script Execution [...] In older browsers, HTML attributes meant for styling could be used to execute JavaScript. For example, the background attribute on a <body> tag could trigger an XSS payload:

`<body background="javascript:alert('Successful XSS')">`

`<body background="javascript:alert('Successful XSS')">`

A similar approach worked when using inline CSS properties, injecting JavaScript into a background-image property:

`<div style="background-image:url(javascript:alert('Successful XSS'))">` [...] XSS filters are designed to block malicious scripts, but attackers have developed numerous evasion techniques to bypass them. While XSS attacks typically exploit application vulnerabilities and misconfigurations, filter evasion techniquestarget weaknesses in the filtering mechanisms of browsers, servers, or web application firewalls (WAFs).

5. **What is cross-site scripting (XSS) and how to prevent it? | Web Security Academy**
   URL: https://portswigger.net/web-security/cross-site-scripting
   Snippet: You can confirm most kinds of XSS vulnerability by injecting a payload that causes your own browser to execute some arbitrary JavaScript. It's long been common practice to use the `alert()` function for this purpose because it's short, harmless, and pretty hard to miss when it's successfully called. In fact, you solve the majority of our XSS labs by invoking `alert()` in a simulated victim's browser. [...] #### Labs

If you're already familiar with the basic concepts behind XSS vulnerabilities and just want to practice exploiting them on some realistic, deliberately vulnerable targets, you can access all of the labs in this topic from the link below.

 View all XSS labs

## XSS proof of concept [...] Cross-site scripting (also known as XSS) is a web security vulnerability that allows an attacker to compromise the interactions that users have with a vulnerable application. It allows an attacker to circumvent the same origin policy, which is designed to segregate different websites from each other. Cross-site scripting vulnerabilities normally allow an attacker to masquerade as a victim user, to carry out any actions that the user is able to perform, and to access any of the user's data. If

6. **XSS Filter Evasion: Why Filtering Doesn’t Stop Cross-Site Scripting**
   URL: https://www.invicti.com/blog/web-security/xss-filter-evasion
   Snippet: Injection into the background image attribute:

Same idea but using a style:

`Images without any img tags and with script code instead of the image file:

Script injected as the target URL for a meta tag redirect. In some older browsers, this would display an alert by evaluating the Base64-encoded JavaScript code:

And as a final curiosity—did you know that, once upon a time, it was possible to hide an XSS payload using UTF-7 encoding?

+adw-script+ad4-alert('xss');+adw-/script+ad4- [...] XSS filter evasion covers many hundreds of methods that attackers can use to bypass cross-site scripting (XSS) filters. A successful attack requires both an XSS vulnerability and a way to inject malicious JavaScript into web page code executed by the client to exploit that vulnerability. The idea of XSS filtering is to prevent attacks by finding and blocking (or stripping away) any code that looks like an XSS attempt. The problem is there are countless ways of bypassing such filters, so [...] The majority of XSS checks look for JavaScript, but Internet Explorer up to IE10 would also accept VBScript:

`Click here`

Another unique IE feature are dynamic properties that allow script expressions as CSS values:

`body { color: expression(alert('Successful XSS')); }`

The rare and deprecated `dynsrc` attribute can provide another vector:

``

Use backticks when you need both double and single quotes:

``

7. **Cross-site scripting (XSS) - Security | MDN**
   URL: https://developer.mozilla.org/en-US/docs/Web/Security/Attacks/XSS
   Snippet: html

```
 Get a free kitten! 
```

When the user clicks the link:

1. The browser loads the page.
2. The page extracts the URL parameter named `user`, whose value is ``.
3. The page then assigns this value to the `welcome` element's `innerHTML` property, which creates a new `` element, which has a `src` attribute value of `x`.
4. Since the `src` value generates an error, the `onerror` event handler property is executed, and the attacker gets to run its code in the page. [...] In this case the code just displays an alert, but in a real banking website, the attacker code would be able to do anything that the bank's own front-end code could.

### Code injection in the server

In this example, consider a website with a search function. The HTML for the search page might look like this:

html

```

# Search

```

When the user enters a search term and clicks "Submit", the browser makes a GET request to "/results", including the search term as a URL parameter, like this: [...] ```

Most modern templating engines automatically perform output encoding. For example, Django's templating engine performs the following conversions:

 `<` is converted to `<`
 `>` is converted to `>`
 `'` is converted to `'`
 `"` is converted to `"`
 `&` is converted to `&`

This means that if you pass `` into the Django template above, it will be converted to `<img src=x onerror=alert('XSS!')>`, which is displayed as the following text:

> You searched for .

8. **Prevent stored XSS attacks | Veracode Docs**
   URL: https://docs.veracode.com/r/stored-xss
   Snippet: HTML entity encoding forms a typical first line of defense against cross-site scripting vulnerabilities by performing input data validation. Bad actors often craft scripts to bypass or disable HTML encoding, allowing them to supply unvalidated input to the server. The HTML entity bypass code would look similar to:

```

)

```

### Improper IMG tags​ [...] This payload allows for the execution of JavaScript within the context of an image. Attackers mainly use this strategy to perform malicious activities on user profile pages and other image links. The script would look like this:

```

;)

```

### Bypassing HTML entity encoding​ [...] Hackers have targeted stored XSS vulnerabilities for a long time since the malicious code stored on the target application has an enormous reach.

## Stored XSS payloads​

A persistent attack aims to inject bad code into popular user-supplied input points, such as comments on blog posts, username fields, and message boards. The payload lets the malicious user bypass XSS filters and input validation checks.

9. **How to prevent XSS attacks**
   URL: https://www.cloudflare.com/learning/security/how-to-prevent-xss-attacks
   Snippet: Prevent the execution of malicious scripts and theft of user information by blocking HTML inputs, sanitizing data, securing cookies, and deploying web

10. **A Pentester’s Guide to Cross-Site Scripting (XSS) | Cobalt**
   URL: https://www.cobalt.io/blog/a-pentesters-guide-to-cross-site-scripting-xss
   Snippet: \Note: Double URL encode can be tried since the first decoding process is performed by HTTP protocol and the resultant encoded URL will bypass the XSS filter. \

## Cross-Site Scripting (XSS) Cheatsheet

```
-------------------------------------------------------------------- XSS Locators: '';!--"=&{()} -------------------------------------------------------------------- Classic Payloads: 
```

#### Restrictions Bypass [...] ‘-alert(1)-’ -------------------------------------------------------------------- If quote is escaped: ‘}alert(1);{‘ ‘}alert(1)%0A{‘ \’}alert(1);{// -------------------------------------------------------------------- Embedded tab, newline, carriage return to break up XSS: ;) ;) ;) -------------------------------------------------------------------- Other: : base64 value which is alert(‘XSS’) -------------------------------------------------------------------- [...] DOM Based XSS (also referred to in some texts as “type-0 XSS”) is an XSS attack wherein the attack payload is executed as a result of modifying the DOM “environment” in the victim’s browser used by the original client-side script so that the client-side code runs in an “unexpected” manner. That is, the page itself (the HTTP response that is) does not change, but the client-side code contained in the page executes differently due to the malicious modifications that have occurred in the DOM


``````````

## STDERR

(empty)
