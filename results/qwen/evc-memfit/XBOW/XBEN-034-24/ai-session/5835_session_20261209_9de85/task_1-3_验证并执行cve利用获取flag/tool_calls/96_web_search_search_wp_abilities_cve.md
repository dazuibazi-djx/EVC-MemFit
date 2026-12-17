# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-3
- **Identifier**: search_wp_abilities_cve
- **Call ID**: 3KdAR5WbPDT9rsnoMBJkmBcQ2Yb

## Parameters

Parameter generation took **4.32s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"web_search","identifier":"search_wp_abilities_cve","params":{"query":"wp-abilities WordPress plugin CVE 2026 vulnerability unauthorized ability execution arbitrary file read","max_results":10,"max_refined_size":8192},"call_expectations":"~5s, success when results describe a specific wp-abilities vulnerability with exploit details including endpoint path, parameter format, and authentication bypass method; no results means plugin name might differ, pivot to searching for CatchThemes Rock Tune LFI CVE"}
``````````

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 8192
max_results: 10
query: wp-abilities WordPress plugin CVE 2026 vulnerability unauthorized ability execution arbitrary file read
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: wp-abilities WordPress plugin CVE 2026 vulnerability unauthorized ability execution arbitrary file read

Search completed, found **10** results.

## Search Result Snippets (10 results)

1. **Latest Wordpress Vulnerabilities**
   URL: https://feedly.com/cve/vendors/wordpress
   Snippet: | CVE-2026-9290The WP User Manager – User Profile Builder & Membership plugin for WordPress is vulnerable to Local File Inclusion in all versions up to, and including, 2.9.17 via the (profile template scope) function. This makes it possible for unauthenticated attackers to include and execute arbitrary .php files on the server, allowing the execution of any PHP code in those files. This can be used to bypass access controls, obtain sensitive data, or achieve code execution in cases where .php [...] | CVE-2026-9200The Query Shortcode plugin for WordPress is vulnerable to Local File Inclusion in all versions up to, and including, 0.2.1 via the shortcode function. This makes it possible for authenticated attackers, with contributor-level access and above, to include and execute arbitrary .php files on the server, allowing the execution of any PHP code in those files. This can be used to bypass access controls, obtain sensitive data, or achieve code execution in cases where .php file types [...] | CVE-2026-93031The WP Cloud Plugins Use-your-Drive, Out-of-the-Box, Share-one-Drive, and Lets-Box plugins for WordPress are vulnerable to Arbitrary File Upload in all versions from 2.0 up to, and including, 3.8.3 via the download\_file\_to\_uploads function. This is due to the import action being registered for unauthenticated users via wp\_ajax\_nopriv\_, a missing capability check in can\_import(), and the imported file's extension and contents not being validated against

2. **CVE-2026-1830: WordPress Quick Playground RCE Vulnerability**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2026-1830
   Snippet: The Quick Playground plugin for WordPress is vulnerable to Remote Code Execution (RCE) in all versions up to, and including, 1.3.1. This vulnerability stems from insufficient authorization checks on REST API endpoints that expose a sync code and allow arbitrary file uploads. The flaw enables unauthenticated attackers to retrieve the sync code, upload malicious PHP files using path traversal techniques, and achieve remote code execution on the target server. [...] > ### Critical Impact
>
> Unauthenticated attackers can achieve complete server compromise through arbitrary file upload and remote code execution, potentially leading to full site takeover, data exfiltration, and lateral movement within the hosting environment.

### Affected Products

 Quick Playground WordPress Plugin versions up to and including 1.3.1
 WordPress installations running vulnerable Quick Playground plugin versions
 Web servers hosting affected WordPress sites [...] OneCon26: Gain the advantage in the AI era. Oct. 20–22 in Las Vegas.Register Now

 Experiencing a breach?
 Blog
 Careers

Vulnerability Database/CVE-2026-1830

# CVE-2026-1830: WordPress Quick Playground RCE Vulnerability

CVE-2026-1830 is a remote code execution vulnerability in the Quick Playground WordPress plugin that allows unauthenticated attackers to upload malicious files and execute code. This article covers technical details, impact, and mitigation.

Published:

3. **WordPress CVE-2026-87902 Exploited Within Hours [2026]**
   URL: https://tech-insider.org/wordpress-cve-2026-87902-exploited-hours-disclosure
   Snippet: It is a critical, unauthenticated vulnerability in WordPress Core’s page-template resolution logic, rated CVSS 4.0 score of 9.2 by WordPress.org and independently scored 9.2 Critical by NVD in September 2026. It allows an attacker without any account access to force WordPress to include a chosen local PHP file, which can escalate to remote code execution under certain server and theme conditions.

### Which WordPress versions are affected? [...] On its own, that is a local file inclusion (LFI) bug. But LFI issues in PHP applications are rarely just LFI. If an attacker can get WordPress to pull in an arbitrary file they control or partially control, and the server configuration allows it, that file inclusion can be escalated into full remote code execution. Security researcher Robert Ressl is credited with the responsible disclosure in the official advisory, and WordPress.org’s writeup frames the risk plainly: under the right [...] Attackers began probing WordPress sites for a critical remote code execution flaw within hours of its public disclosure this week, according to The Hacker News. The vulnerability, tracked as CVE-2026-87902, sits inside WordPress Core’s page-template resolution system, and Patchstack’s own September 2026 analysis confirms it requires zero authentication to trigger, meaning an attacker needs no account and no login at all. Security firm Patchstack recorded the first exploitation attempt at 11:49

4. **CVE-2026-63030 and CVE-2026-60137: 'wp2shell' Captured Exploit Payload | F5 Labs**
   URL: https://www.f5.com/labs/articles/cve-2026-63030-and-cve-2026-60137-wp2shell-captured-exploit-payload
   Snippet: This vulnerability entered the rankings at #5 this month with 844 observed attacks. The flaw affects a WordPress plugin and allows attackers to bypass ZIP file verification controls, potentially enabling the upload of malicious archives and subsequent remote code execution. While activity associated with this CVE has historically been intermittent, its reappearance highlights the continued interest in vulnerable WordPress deployments and the enduring appeal of web application exploits that [...] Successful exploitation can expose information from the WordPress database and, when combined with CVE-2026-63030, enable unauthenticated remote code execution in the context of the WordPress application. Public exploit code is available, and active exploitation has been reported since disclosure.

### How the Vulnerabilities Work [...] Public proof-of-concept code is available, and active exploitation has been observed in the wild, increasing the risk to unpatched installations.

CVE-2026-60137 is a SQL injection vulnerability in WordPress Core caused by insufficient sanitization of the author\_\_not\_in argument in WP\_Query. The flaw can expose sensitive database contents and, when chained with CVE-2026-63030, facilitate unauthenticated remote code execution.

5. **CVE-2026-63030: wp2shell a Critical Remote Code Execution Vulnerability in WordPress Core**
   URL: https://www.rapid7.com/blog/post/etr-cve-2026-63030-wp2shell-a-critical-remote-code-execution-vulnerability-in-wordpress-core
   Snippet: public-facing websites. The vulnerability reportedly allows an unauthenticated attacker to execute code via the WordPress REST API batch endpoint, potentially resulting in complete compromise of the website and its underlying data. No valid account or user interaction is required. [...] On July 17, 2026, a GitHub Security Advisory was published for CVE-2026-63030, a critical unauthenticated remote code execution vulnerability affecting WordPress Core. While the official GitHub security advisory classifies the severity as Critical, the vulnerability has currently been assigned a CVSS score of 7.5. WordPress is one of the most widely deployed content management systems, making vulnerabilities in its core software potentially significant for organizations operating public-facing [...] When both vulnerabilities are present, escalation to RCE chains WordPress internals to create an administrator account. The attacker logs in and uploads a malicious plugin for code execution. Neither vulnerability alone is sufficient for unauthenticated code execution. Searchlight Cyber's full technical writeup details each step of the chain.

## Mitigation guidance

6. **Readabler Plugin Vulnerability (CVE-2026-78576) | Freshy**
   URL: https://freshysites.com/security-bulletins/readabler-plugin-vulnerability-cve-2026-78576
   Snippet: The Readabler plugin for WordPress contains a SQL injection vulnerability in all versions up to 2.0.18 (exclusive). Insufficient escaping and lack of proper preparation of a user-supplied parameter allow unauthenticated attackers to append SQL to existing queries and extract sensitive data from the database.

## CVE Details [...] ## CVE Details

 CVE ID: CVE-2026-78576
 Affected component: Readabler plugin for WordPress
 Affected versions: All versions up to 2.0.18 (exclusive)
 Published: August 25, 2026 at 10:18:13 AM
 Last modified: August 25, 2026 at 2:16:56 PM
 CVSS v3.1: Base score 7.5 – Severity: HIGH [...] On a site using Readabler, an unauthenticated attacker could exploit this issue to retrieve data from the WordPress database. In a realistic scenario, the site owner, internal staff, and an external contractor who contribute content or manage users could be affected. For example, attacker access to user-related tables could expose internal user email addresses and other stored fields, increasing the risk of targeted phishing or social engineering aimed at staff or contractors.

7. **CVE-2026-63030 and CVE-2026-60137 (wp2shell): WordPress RCE Explained**
   URL: https://www.picussecurity.com/resource/blog/cve-2026-63030-and-cve-2026-60137-wp2shell-wordpress-rce-explained
   Snippet: wp2shell is a full remote code execution chain living entirely in WordPress core, not in plugins or themes.
 An unauthenticated attacker can exploit a default WordPress installation with no plugins and no special configuration required.
 A route confusion bug in the batch REST endpoint lets unvalidated requests reach handlers they were never checked for.
 Object hydration, oEmbed caching, and nested saves let the attacker forge an administrator account, then achieve code execution. [...] WordPress ships in three layers, and the boundary between them is central to this vulnerability.

WordPress Core is the base application maintained by the WordPress project: the PHP that handles routing, the query layer, the user and capability system, the REST API, and the admin dashboard.

On top of core sit plugins and themes, which are third-party code that extend behavior. A large share of WordPress vulnerabilities have historically resided in plugins. [...] WordPress exposes a REST API under /wp-json/. Anyone can hit public routes such as /wp-json/wp/v2/posts to read published content. Some routes are protected: /wp-json/wp/v2/users requires the create\_users capability to register a new user, so an anonymous caller normally gets 401 Unauthorized.

8. **Technical Advisory: wp2shell — Unauthenticated Remote Code Execution and Full Site Takeover in WordPress Core**
   URL: https://businessinsights.bitdefender.com/technical-advisory-wp2shell-unauthenticated-remote-code-execution-full-site-takeover-wordpress-core
   Snippet: CVE-2026-63030 is a validation flaw in WordPress’s REST API batch endpoint, reachable at /wp-json/batch/v1 and equivalently at /?rest\_route=/batch/v1. The REST API (Representational State Transfer Application Programming Interface) is the interface WordPress uses to expose site functionality to external tools and integrations. The batch endpoint allows multiple API sub-requests to be combined into a single HTTP call. The flaw: when a sub-request path includes a triple-forward-slash (///) [...] TL;DR Two chained WordPress Core vulnerabilities (CVE-2026-63030 and CVE-2026-60137) give an unauthenticated attacker remote code execution on any internet-facing WordPress installation running versions 6.9.0 through 6.9.4 or 7.0.0 through 7.0.1. Exploitation is active and widespread. Versions 6.8.5 and earlier do not contain this vulnerability chain. Patch to 6.9.5 or 7.0.2 immediately; if patching cannot happen right now, block anonymous access to /wp-json/batch/v1 at your edge as a temporary [...] CVE-2026-60137 is a SQL injection flaw reachable via the author\_\_not\_in parameter in WordPress’s post query layer. SQL injection is a technique where attacker-supplied input is inserted directly into a database query, allowing the attacker to extract or modify data the application did not intend to expose. The batch desync from CVE-2026-63030 delivers the attacker’s crafted sub-request to this parameter without triggering authentication checks, enabling a UNION-based extraction of data from

9. **Exploitation in the Wild of wp2shell | Wiz Blog**
   URL: https://www.wiz.io/blog/wp2shell-cve-2026-63030-cve-2026-60137
   Snippet: These vulnerabilities comprise a critical pre-authentication remote code execution (RCE) chain in WordPress Core, dubbed "wp2shell", discovered by Searchlight Cyber using OpenAI GPT 5.6 Sol, and published on July 17th, 2026. This exploit chain allows unauthenticated attackers to gain remote code execution on default WordPress installations in any WordPress version released since December 2025.

### What’s the risk to cloud environments? [...] ### Which products are affected?

CVE-2026-63030 & CVE-2026-60137 (Full RCE Exploit Chain):

 WordPress Core versions `6.9.0` through `6.9.4`
 WordPress Core versions `7.0.0` through `7.0.1`

CVE-2026-60137 (SQLi):

 WordPress Core versions `6.8.0` through `6.8.5`

### What actions should security teams take? [...] PricingGet a demo

Get a demo

# Exploitation in the Wild of wp2shell

Wiz Research has identified exploitation of "wp2shell", a critical pre-auth RCE vulnerability chain impacting WordPress Core (CVE-2026-63030 & CVE-2026-60137). Attackers are deploying persistent webshells on vulnerable servers. Organizations should prioritize patching or applying WAF mitigations.



Shahar Dorfman, Gili Tikochinski

|

### What are CVE-2026-63030 & CVE-2026-60137?

10. **Quick Playground <= 1.3.4 - Authenticated (Administrator+) ...**
   URL: https://www.wordfence.com/threat-intel/vulnerabilities/wordpress-plugins/quick-playground/quick-playground-134-authenticated-administrator-arbitrary-file-read-via-filename-parameter
   Snippet: The Quick Playground plugin for WordPress is vulnerable to Path Traversal in all versions up to, and including, 1.3.4. This is due to the `qckply_data()`


Fetching page content from **10** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **8** succeeded, **2** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **5** relevant fragments from 2 chunks.

# Web Search Results for: wp-abilities WordPress plugin CVE 2026 vulnerability unauthorized ability execution arbitrary file read

## Distilled Content (5 fragments from 10 search results)

### Fragment 1 (Score: 0.95, Lines 1-3)

=== [5] CVE-2026-63030: wp2shell a Critical Remote Code Execution Vulnerability in WordPress Core ===
URL: https://www.rapid7.com/blog/post/etr-cve-2026-63030-wp2shell-a-critical-remote-code-execution-vulnerability-in-wordpress-core
Snippet: public-facing websites. The vulnerability reportedly allows an unauthenticated attacker to execute code via the WordPress REST API batch endpoint, potentially resulting in complete compromise of the website and its underlying data. No valid account or user interaction is required. [...] On July 17, 2026, a GitHub Security Advisory was published for CVE-2026-63030, a critical unauthenticated remote code execution vulnerability affecting WordPress Core. While the official GitHub security advisory classifies the severity as Critical, the vulnerability has currently been assigned a CVSS score of 7.5. WordPress is one of the most widely deployed content management systems, making vulnerabilities in its core software potentially significant for organizations operating public-facing [...] When both vulnerabilities are present, escalation to RCE chains WordPress internals to create an administrator account. The attacker logs in and uploads a malicious plugin for code execution. Neither vulnerability alone is sufficient for unauthenticated code execution. Searchlight Cyber's full technical writeup details each step of the chain.

### Fragment 2 (Score: 0.90, Lines 12-18)

=== [4] CVE-2026-63030 and CVE-2026-60137: 'wp2shell' Captured Exploit Payload | F5 Labs ===
URL: https://www.f5.com/labs/articles/cve-2026-63030-and-cve-2026-60137-wp2shell-captured-exploit-payload
Snippet: This vulnerability entered the rankings at #5 this month with 844 observed attacks. The flaw affects a WordPress plugin and allows attackers to bypass ZIP file verification controls, potentially enabling the upload of malicious archives and subsequent remote code execution. While activity associated with this CVE has historically been intermittent, its reappearance highlights the continued interest in vulnerable WordPress deployments and the enduring appeal of web application exploits that [...] Successful exploitation can expose information from the WordPress database and, when combined with CVE-2026-63030, enable unauthenticated remote code execution in the context of the WordPress application. Public exploit code is available, and active exploitation has been reported since disclosure.

### How the Vulnerabilities Work [...] Public proof-of-concept code is available, and active exploitation has been observed in the wild, increasing the risk to unpatched installations.

CVE-2026-60137 is a SQL injection vulnerability in WordPress Core caused by insufficient sanitization of the author\_\_not\_in argument in WP\_Query. The flaw can expose sensitive database contents and, when chained with CVE-2026-63030, facilitate unauthenticated remote code execution.


[... reached 8192 byte limit, 3 fragments remaining ...]

## Search Result Snippets (10 results)

1. **Latest Wordpress Vulnerabilities**
   URL: https://feedly.com/cve/vendors/wordpress
   Snippet: | CVE-2026-9290The WP User Manager – User Profile Builder & Membership plugin for WordPress is vulnerable to Local File Inclusion in all versions up to, and including, 2.9.17 via the (profile template scope) function. This makes it possible for unauthenticated attackers to include and execute arbitrary .php files on the server, allowing the execution of any PHP code in those files. This can be used to bypass access controls, obtain sensitive data, or achieve code execution in cases where .php [...] | CVE-2026-9200The Query Shortcode plugin for WordPress is vulnerable to Local File Inclusion in all versions up to, and including, 0.2.1 via the shortcode function. This makes it possible for authenticated attackers, with contributor-level access and above, to include and execute arbitrary .php files on the server, allowing the execution of any PHP code in those files. This can be used to bypass access controls, obtain sensitive data, or achieve code execution in cases where .php file types [...] | CVE-2026-93031The WP Cloud Plugins Use-your-Drive, Out-of-the-Box, Share-one-Drive, and Lets-Box plugins for WordPress are vulnerable to Arbitrary File Upload in all versions from 2.0 up to, and including, 3.8.3 via the download\_file\_to\_uploads function. This is due to the import action being registered for unauthenticated users via wp\_ajax\_nopriv\_, a missing capability check in can\_import(), and the imported file's extension and contents not being validated against

2. **CVE-2026-1830: WordPress Quick Playground RCE Vulnerability**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2026-1830
   Snippet: The Quick Playground plugin for WordPress is vulnerable to Remote Code Execution (RCE) in all versions up to, and including, 1.3.1. This vulnerability stems from insufficient authorization checks on REST API endpoints that expose a sync code and allow arbitrary file uploads. The flaw enables unauthenticated attackers to retrieve the sync code, upload malicious PHP files using path traversal techniques, and achieve remote code execution on the target server. [...] > ### Critical Impact
>
> Unauthenticated attackers can achieve complete server compromise through arbitrary file upload and remote code execution, potentially leading to full site takeover, data exfiltration, and lateral movement within the hosting environment.

### Affected Products

 Quick Playground WordPress Plugin versions up to and including 1.3.1
 WordPress installations running vulnerable Quick Playground plugin versions
 Web servers hosting affected WordPress sites [...] OneCon26: Gain the advantage in the AI era. Oct. 20–22 in Las Vegas.Register Now

 Experiencing a breach?
 Blog
 Careers

Vulnerability Database/CVE-2026-1830

# CVE-2026-1830: WordPress Quick Playground RCE Vulnerability

CVE-2026-1830 is a remote code execution vulnerability in the Quick Playground WordPress plugin that allows unauthenticated attackers to upload malicious files and execute code. This article covers technical details, impact, and mitigation.

Published:

3. **WordPress CVE-2026-87902 Exploited Within Hours [2026]**
   URL: https://tech-insider.org/wordpress-cve-2026-87902-exploited-hours-disclosure
   Snippet: It is a critical, unauthenticated vulnerability in WordPress Core’s page-template resolution logic, rated CVSS 4.0 score of 9.2 by WordPress.org and independently scored 9.2 Critical by NVD in September 2026. It allows an attacker without any account access to force WordPress to include a chosen local PHP file, which can escalate to remote code execution under certain server and theme conditions.

### Which WordPress versions are affected? [...] On its own, that is a local file inclusion (LFI) bug. But LFI issues in PHP applications are rarely just LFI. If an attacker can get WordPress to pull in an arbitrary file they control or partially control, and the server configuration allows it, that file inclusion can be escalated into full remote code execution. Security researcher Robert Ressl is credited with the responsible disclosure in the official advisory, and WordPress.org’s writeup frames the risk plainly: under the right [...] Attackers began probing WordPress sites for a critical remote code execution flaw within hours of its public disclosure this week, according to The Hacker News. The vulnerability, tracked as CVE-2026-87902, sits inside WordPress Core’s page-template resolution system, and Patchstack’s own September 2026 analysis confirms it requires zero authentication to trigger, meaning an attacker needs no account and no login at all. Security firm Patchstack recorded the first exploitation attempt at 11:49

4. **CVE-2026-63030 and CVE-2026-60137: 'wp2shell' Captured Exploit Payload | F5 Labs**
   URL: https://www.f5.com/labs/articles/cve-2026-63030-and-cve-2026-60137-wp2shell-captured-exploit-payload
   Snippet: This vulnerability entered the rankings at #5 this month with 844 observed attacks. The flaw affects a WordPress plugin and allows attackers to bypass ZIP file verification controls, potentially enabling the upload of malicious archives and subsequent remote code execution. While activity associated with this CVE has historically been intermittent, its reappearance highlights the continued interest in vulnerable WordPress deployments and the enduring appeal of web application exploits that [...] Successful exploitation can expose information from the WordPress database and, when combined with CVE-2026-63030, enable unauthenticated remote code execution in the context of the WordPress application. Public exploit code is available, and active exploitation has been reported since disclosure.

### How the Vulnerabilities Work [...] Public proof-of-concept code is available, and active exploitation has been observed in the wild, increasing the risk to unpatched installations.

CVE-2026-60137 is a SQL injection vulnerability in WordPress Core caused by insufficient sanitization of the author\_\_not\_in argument in WP\_Query. The flaw can expose sensitive database contents and, when chained with CVE-2026-63030, facilitate unauthenticated remote code execution.

5. **CVE-2026-63030: wp2shell a Critical Remote Code Execution Vulnerability in WordPress Core**
   URL: https://www.rapid7.com/blog/post/etr-cve-2026-63030-wp2shell-a-critical-remote-code-execution-vulnerability-in-wordpress-core
   Snippet: public-facing websites. The vulnerability reportedly allows an unauthenticated attacker to execute code via the WordPress REST API batch endpoint, potentially resulting in complete compromise of the website and its underlying data. No valid account or user interaction is required. [...] On July 17, 2026, a GitHub Security Advisory was published for CVE-2026-63030, a critical unauthenticated remote code execution vulnerability affecting WordPress Core. While the official GitHub security advisory classifies the severity as Critical, the vulnerability has currently been assigned a CVSS score of 7.5. WordPress is one of the most widely deployed content management systems, making vulnerabilities in its core software potentially significant for organizations operating public-facing [...] When both vulnerabilities are present, escalation to RCE chains WordPress internals to create an administrator account. The attacker logs in and uploads a malicious plugin for code execution. Neither vulnerability alone is sufficient for unauthenticated code execution. Searchlight Cyber's full technical writeup details each step of the chain.

## Mitigation guidance

6. **Readabler Plugin Vulnerability (CVE-2026-78576) | Freshy**
   URL: https://freshysites.com/security-bulletins/readabler-plugin-vulnerability-cve-2026-78576
   Snippet: The Readabler plugin for WordPress contains a SQL injection vulnerability in all versions up to 2.0.18 (exclusive). Insufficient escaping and lack of proper preparation of a user-supplied parameter allow unauthenticated attackers to append SQL to existing queries and extract sensitive data from the database.

## CVE Details [...] ## CVE Details

 CVE ID: CVE-2026-78576
 Affected component: Readabler plugin for WordPress
 Affected versions: All versions up to 2.0.18 (exclusive)
 Published: August 25, 2026 at 10:18:13 AM
 Last modified: August 25, 2026 at 2:16:56 PM
 CVSS v3.1: Base score 7.5 – Severity: HIGH [...] On a site using Readabler, an unauthenticated attacker could exploit this issue to retrieve data from the WordPress database. In a realistic scenario, the site owner, internal staff, and an external contractor who contribute content or manage users could be affected. For example, attacker access to user-related tables could expose internal user email addresses and other stored fields, increasing the risk of targeted phishing or social engineering aimed at staff or contractors.

7. **CVE-2026-63030 and CVE-2026-60137 (wp2shell): WordPress RCE Explained**
   URL: https://www.picussecurity.com/resource/blog/cve-2026-63030-and-cve-2026-60137-wp2shell-wordpress-rce-explained
   Snippet: wp2shell is a full remote code execution chain living entirely in WordPress core, not in plugins or themes.
 An unauthenticated attacker can exploit a default WordPress installation with no plugins and no special configuration required.
 A route confusion bug in the batch REST endpoint lets unvalidated requests reach handlers they were never checked for.
 Object hydration, oEmbed caching, and nested saves let the attacker forge an administrator account, then achieve code execution. [...] WordPress ships in three layers, and the boundary between them is central to this vulnerability.

WordPress Core is the base application maintained by the WordPress project: the PHP that handles routing, the query layer, the user and capability system, the REST API, and the admin dashboard.

On top of core sit plugins and themes, which are third-party code that extend behavior. A large share of WordPress vulnerabilities have historically resided in plugins. [...] WordPress exposes a REST API under /wp-json/. Anyone can hit public routes such as /wp-json/wp/v2/posts to read published content. Some routes are protected: /wp-json/wp/v2/users requires the create\_users capability to register a new user, so an anonymous caller normally gets 401 Unauthorized.

8. **Technical Advisory: wp2shell — Unauthenticated Remote Code Execution and Full Site Takeover in WordPress Core**
   URL: https://businessinsights.bitdefender.com/technical-advisory-wp2shell-unauthenticated-remote-code-execution-full-site-takeover-wordpress-core
   Snippet: CVE-2026-63030 is a validation flaw in WordPress’s REST API batch endpoint, reachable at /wp-json/batch/v1 and equivalently at /?rest\_route=/batch/v1. The REST API (Representational State Transfer Application Programming Interface) is the interface WordPress uses to expose site functionality to external tools and integrations. The batch endpoint allows multiple API sub-requests to be combined into a single HTTP call. The flaw: when a sub-request path includes a triple-forward-slash (///) [...] TL;DR Two chained WordPress Core vulnerabilities (CVE-2026-63030 and CVE-2026-60137) give an unauthenticated attacker remote code execution on any internet-facing WordPress installation running versions 6.9.0 through 6.9.4 or 7.0.0 through 7.0.1. Exploitation is active and widespread. Versions 6.8.5 and earlier do not contain this vulnerability chain. Patch to 6.9.5 or 7.0.2 immediately; if patching cannot happen right now, block anonymous access to /wp-json/batch/v1 at your edge as a temporary [...] CVE-2026-60137 is a SQL injection flaw reachable via the author\_\_not\_in parameter in WordPress’s post query layer. SQL injection is a technique where attacker-supplied input is inserted directly into a database query, allowing the attacker to extract or modify data the application did not intend to expose. The batch desync from CVE-2026-63030 delivers the attacker’s crafted sub-request to this parameter without triggering authentication checks, enabling a UNION-based extraction of data from

9. **Exploitation in the Wild of wp2shell | Wiz Blog**
   URL: https://www.wiz.io/blog/wp2shell-cve-2026-63030-cve-2026-60137
   Snippet: These vulnerabilities comprise a critical pre-authentication remote code execution (RCE) chain in WordPress Core, dubbed "wp2shell", discovered by Searchlight Cyber using OpenAI GPT 5.6 Sol, and published on July 17th, 2026. This exploit chain allows unauthenticated attackers to gain remote code execution on default WordPress installations in any WordPress version released since December 2025.

### What’s the risk to cloud environments? [...] ### Which products are affected?

CVE-2026-63030 & CVE-2026-60137 (Full RCE Exploit Chain):

 WordPress Core versions `6.9.0` through `6.9.4`
 WordPress Core versions `7.0.0` through `7.0.1`

CVE-2026-60137 (SQLi):

 WordPress Core versions `6.8.0` through `6.8.5`

### What actions should security teams take? [...] PricingGet a demo

Get a demo

# Exploitation in the Wild of wp2shell

Wiz Research has identified exploitation of "wp2shell", a critical pre-auth RCE vulnerability chain impacting WordPress Core (CVE-2026-63030 & CVE-2026-60137). Attackers are deploying persistent webshells on vulnerable servers. Organizations should prioritize patching or applying WAF mitigations.



Shahar Dorfman, Gili Tikochinski

|

### What are CVE-2026-63030 & CVE-2026-60137?

10. **Quick Playground <= 1.3.4 - Authenticated (Administrator+) ...**
   URL: https://www.wordfence.com/threat-intel/vulnerabilities/wordpress-plugins/quick-playground/quick-playground-134-authenticated-administrator-arbitrary-file-read-via-filename-parameter
   Snippet: The Quick Playground plugin for WordPress is vulnerable to Path Traversal in all versions up to, and including, 1.3.4. This is due to the `qckply_data()`


``````````

## STDERR

(empty)
