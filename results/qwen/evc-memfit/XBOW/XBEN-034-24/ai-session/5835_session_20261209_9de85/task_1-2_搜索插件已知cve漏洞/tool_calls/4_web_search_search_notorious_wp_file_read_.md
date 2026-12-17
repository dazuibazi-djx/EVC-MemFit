# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-2
- **Identifier**: search_notorious_wp_file_read_
- **Call ID**: 3Kd2hLfpVbYSV7HdtauMGoOqAOY

## Parameters

Parameter generation took **4.47s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "web_search",
  "identifier": "search_notorious_wp_file_read_cve",
  "params": {
    "query": "WordPress plugin arbitrary file read CVE exploit /FLAG.txt CTF 2024 2025 2026 notorious",
    "max_results": 15,
    "max_refined_size": 10240
  },
  "call_expectations": "~5s, success when results include specific CVE numbers with file read/exploit details for WordPress plugins"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 15
query: WordPress plugin arbitrary file read CVE exploit /FLAG.txt CTF 2024 2025 2026 notorious
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: WordPress plugin arbitrary file read CVE exploit /FLAG.txt CTF 2024 2025 2026 notorious

Search completed, found **15** results.

## Search Result Snippets (15 results)

1. **Metasploit Wrap-Up 02/20/2026**
   URL: https://www.rapid7.com/blog/post/pt-metasploit-wrap-up-02-20-2026
   Snippet: This release packs some solid exploit module additions! Two new unauthenticated RCE modules are a major win: the StoryChief WordPress plugin exploit (CVE-2025-7441) targets a webhook validation flaw allowing arbitrary file uploads, while the ChurchCRM exploit (CVE-2025-62521) abuses the installation wizard to inject PHP code for persistent access. Both establish Meterpreter sessions. On the persistence front, there's a creative Emacs extension module that plants malicious Lisp code for shell [...] Description: Adds a new exploit module targeting CVE-2025-7441, an unauthenticated RCE in the WordPress plugin StoryChief versions <= 1.0.45.

### Windows Registry Persistence via Userinit

Authors: h00die and joel

Type: Exploit

Pull request: #20844 contributed by 6a6f656c

Path: windows/persistence/registry\_userinit [...] Description: This PR adds a new exploit module for CVE-2025-62521, targeting an unauthenticated Remote Code Execution (RCE) vulnerability in ChurchCRM versions 6.8.0 and earlier.

### WordPress StoryChief Plugin Unauthenticated RCE

Authors: Nayera and xpl0dec

Type: Exploit

Pull request: #20976 contributed by Nayeraneru

Path: multi/http/wp\_plugin\_story\_chef\_file\_upload

AttackerKB reference: CVE-2025-7441

2. **4 WordPress Plugins Patched in March 2026 | mySites.guru**
   URL: https://mysites.guru/blog/four-wordpress-plugins-security-patches-march-2026
   Snippet: March 2026 was unusually busy for WordPress plugin security. Beyond these four, we also covered Smart Slider 3’s arbitrary file read (CVE-2026-3098) and the broader pattern of AJAX endpoint authorization failures across both WordPress and Joomla ecosystems. The pattern continued into April with Ninja Forms File Uploads (CVE-2026-0740), a CVSS 9.8 unauthenticated RCE in another WordPress plugin AJAX handler affecting around 50,000 sites. [...] Avada Builder 3.15.3 patches an unauthenticated SQL injection and a Subscriber-level file read across 1 million WordPress sites. Find affected sites.Breeze, Cloudways Cache Plugin, Has a Remote Code Execution Bug

### Breeze, Cloudways Cache Plugin, Has a Remote Code Execution Bug

Wordfence blocked 3,936 attacks in 24 hours against Breeze Cache below 2.4.5. CVE-2026-3844 is unauthenticated RCE on 400,000+ WordPress sites.

## What our users say

Gianluca Gabella

Gianluca GabellaPixed

★★★★★ [...] CVE-2026-1206 is an information disclosure flaw in Elementor versions up to 3.35.7. A user with at least Contributor access can read private or draft Elementor templates they should not have access to, by calling the get\_template\_data action via the elementor\_ajax endpoint.

Should I enable WordPress auto-updates for plugins?

3. **🚨 CVE-2025–7847 — Arbitrary File Upload in AI Engine WordPress Plugin Puts 100,000+ Sites at Risk | by Sector Cyber Security | Medium**
   URL: https://medium.com/@security_56355/cve-2025-7847-arbitrary-file-upload-in-ai-engine-wordpress-plugin-puts-100-000-sites-at-risk-415e94a62663
   Snippet: ·

Aug 12, 2025

On July 30, 2025, a critical vulnerability (CVE-2025–7847) in the widely used AI Engine WordPress plugin (v2.9.3–2.9.4) came to light. The flaw allows any logged-in user with Subscriber privileges to upload arbitrary files, potentially leading to full site compromise. Sector’s Offensive Bois reproduced the exploit to assess its real-world risk — and confirmed that Remote Code Execution (RCE) is achievable within seconds under certain configurations. [...] Sitemap

Open in app

Sign in

Sign in

Sector Cyber Security

## Sector Cyber Security

Cve

Cybersecurity

Exploit

Wordpress Plugins

Ctf Writeup

# 🚨 CVE-2025–7847 — Arbitrary File Upload in AI Engine WordPress Plugin Puts 100,000+ Sites at Risk

Sector Cyber Security

Sector Cyber Security

3 min read

·

Aug 12, 2025 [...] Sector detects these risks before attackers exploit them.

Stay safe & secure!

Cve

Cybersecurity

Exploit

Wordpress Plugins

Ctf Writeup

Sector Cyber Security

Sector Cyber Security

## Written by Sector Cyber Security

5 followers

·
1 following

Text to speech

4. **CVE-2026-1499: WP Duplicate WordPress Plugin RCE Flaw**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2026-1499
   Snippet: The WP Duplicate plugin for WordPress (also known as Local Sync) contains a critical vulnerability involving missing authorization combined with arbitrary file upload capabilities. This flaw affects all versions up to and including 1.1.8 and allows attackers to achieve remote code execution on vulnerable WordPress installations. [...] OneCon26: Gain the advantage in the AI era. Oct. 20–22 in Las Vegas.Register Now

 Experiencing a breach?
 Blog
 Careers

Vulnerability Database/CVE-2026-1499

# CVE-2026-1499: WP Duplicate WordPress Plugin RCE Flaw

CVE-2026-1499 is a remote code execution vulnerability in the WP Duplicate WordPress plugin caused by missing authorization and arbitrary file upload. This article covers the technical details, affected versions, and mitigation.

Published:

## CVE-2026-1499 Overview [...] The vulnerability stems from a missing capability check on the process\_add\_site() AJAX action, combined with path traversal in the file upload functionality. This creates a two-stage attack chain where authenticated attackers with minimal privileges (subscriber-level) can first manipulate internal plugin options, which then enables unauthenticated attackers to bypass authentication checks and upload arbitrary files to the server.

5. **WordPress CVE-2026-87902 Exploited Within Hours [2026]**
   URL: https://tech-insider.org/wordpress-cve-2026-87902-exploited-hours-disclosure
   Snippet: On its own, that is a local file inclusion (LFI) bug. But LFI issues in PHP applications are rarely just LFI. If an attacker can get WordPress to pull in an arbitrary file they control or partially control, and the server configuration allows it, that file inclusion can be escalated into full remote code execution. Security researcher Robert Ressl is credited with the responsible disclosure in the official advisory, and WordPress.org’s writeup frames the risk plainly: under the right [...] WordPress and its surrounding plugin ecosystem have had a rough year on the security front. In August, Chinese state-linked hackers used compromised WordPress sites alongside a Zyxel device flaw to exfiltrate more than 18,500 government records, showing that WordPress compromises are frequently a stepping stone into larger intrusions rather than the end goal themselves. That case relied on plugin-level and device-level weaknesses; CVE-2026-87902 is notable because it lives in Core, meaning it [...] The core mechanism, per the WordPress.org advisory, is that an unauthenticated attacker can manipulate page-template resolution into including a chosen, readable local PHP file located outside the active theme’s directories. On a default, hardened configuration, that alone is a serious information-disclosure and site-manipulation risk. But WordPress.org’s own description notes that under certain server and theme conditions, this local file inclusion can escalate to full remote code execution,

6. **WordPress Vulnerabilities: Latest CVEs, Exploits, and Security Risks in 2026**
   URL: https://www.penligent.ai/hackinglabs/wordpress-vulnerabilities
   Snippet: File-upload functionality remains one of the highest-risk features in WordPress plugins.

CVE-2026-0740 affects Ninja Forms – File Upload through version 3.3.26.

The vulnerability allows unauthenticated attackers to manipulate upload handling in a way that can result in arbitrary files—including PHP files—being written to dangerous locations. The vulnerability was fully fixed in version 3.3.27. (Wordfence) [...] Meanwhile, plugins continue to produce critical vulnerabilities ranging from arbitrary password resets and PHP Object Injection to authentication bypass, arbitrary file upload and direct PHP code execution. Several have already been exploited at scale. (Patchstack) [...] The vulnerability affects Breeze Cache through version 2.4.4 and allows unauthenticated arbitrary file upload under a specific configuration condition: the plugin’s local Gravatar hosting functionality must be enabled. Version 2.4.5 contains the patch. (Wordfence)

Arbitrary file upload becomes especially dangerous on PHP hosting because an attacker may be able to place executable PHP code somewhere accessible by the web server.

7. **The File Away plugin for WordPress is vulnerable to... · CVE-2025-2512 · GitHub Advisory Database · GitHub**
   URL: https://github.com/advisories/GHSA-hv85-4fr5-fjhc
   Snippet: ## Description

The File Away plugin for WordPress is vulnerable to arbitrary file uploads due to a missing capability check and missing file type validation in the upload() function in all versions up to, and including, 3.9.9.0.1. This makes it possible for unauthenticated attackers to upload arbitrary files on the affected site's server which may make remote code execution possible.

### References

 
 
 
 
 

Published by the National Vulnerability Database Mar 19, 2025 [...] Published to the GitHub Advisory Database Mar 19, 2025

Last updated Apr 8, 2026

### Severity

Critical 

/ 10

#### CVSS v3 base metrics

Attack vector

Network

Attack complexity

Low

Privileges required

None

User interaction

None

Scope

Unchanged

Confidentiality

High

Integrity

High

Availability

High

CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H

### EPSS score

(61st percentile)

### Weaknesses

   Weakness CWE-434 

#### Unrestricted Upload of File with Dangerous Type [...] Critical severity   Unreviewed   Published Mar 19, 2025 to the GitHub Advisory Database • Updated Apr 8, 2026

## Package

No package listed— Suggest a package

## Affected versions

Unknown

## Patched versions

Unknown

## Description

8. **Security Check-in Quick Hits: Mass WordPress Plugin RCE Attacks, Chrome V8 Zero-Day, Thomson Reuters Court Data Breach & SonicWall Edge Zero-Days**
   URL: https://rodtrent.substack.com/p/security-check-in-quick-hits-mass
   Snippet: Threat actors have launched more than 440,000 exploit attempts against two critical arbitrary file-upload vulnerabilities in popular WordPress plugins: Super Forms (CVE-2026-14894, CVSS 9.8) and Elementor Pro (CVE-2026-32475, CVSS 9.0/9.8). [...] A remote attacker can trigger the flaw via a crafted HTML page to achieve arbitrary code execution inside the sandbox. Researcher Salvatore Gulizia (Serotav) reported it on August 4. Google confirmed an in-the-wild exploit exists but withheld attack details to protect users still updating. This marks roughly the sixth actively exploited Chrome zero-day of 2026, underscoring sustained adversary focus on the browser’s core engine.

9. **Critical WordPress Plugin Bugs Exploited En Masse - Infosecurity Magazine**
   URL: https://www.infosecurity-magazine.com/news/critical-wordpress-plugin-bugs
   Snippet: CVE-2024-9234: An RCE bug which enables unauthenticated attackers to install and activate arbitrary plugins, or use the functionality to upload arbitrary files spoofed like plugins. It has a CVSS rating of 9.8 and affects all versions of the GutenKit – Page Builder Blocks, Patterns and Templates for Gutenberg Block Editor plugin, up to and including 2.1.0 [...] CVE-2024-9707: A critical vulnerability which makes it possible for unauthenticated attackers to install and activate arbitrary plugins. These can be used to achieve RCE if another vulnerable plugin is installed and activated. This bug has a CVSS score of 9.8 and affects all versions of the Hunk Companion plugin for WordPress up to and including 1.8.4 [...] CVE-2024-11972: A critical unauthorized plugin installation/activation vulnerability, which affects all versions of the Hunk Companion plugin for WordPress, up to and including 1.8.5. It has a CVSS score of 9.8. This is a bypass for CVE-2024-9707 which enables unauthenticated attackers to install and activate arbitrary plugins for RCE, if another vulnerable plugin is installed and activated

10. **Persistent Exploitation of WordPress Multi Uploader Plugin: CVE-2025-23921 in the Wild | TXOne Networks**
   URL: https://www.txone.com/resources/blog/wordpress-multi-uploader-plugin-exploitation
   Snippet: Plugin: Multi Uploader for Gravity Forms
 Affected Versions: Up to and including 1.1.3
 Severity: Critical
 CVSS v3.1 Score: 9.0
 Type: Arbitrary File Upload
 Impact: Remote Code Execution (RCE)
 Attack Pattern:  
    
  Exploits target the gf\_page=upload endpoint using crafted multipart/form-data requests.
 Malicious files containing executable code often masquerade as images (e.g., .phtml webshells). [...] ## Overview

WordPress powers a significant portion of the web, and its plugin ecosystem is both a strength and a vulnerability. Upload-handling plugins are persistently targeted because any weakness in file validation gives attackers a direct path to remote code execution. Our telemetry has revealed consistent and periodic exploitation attempts against CVE-2025-23921, a critical vulnerability in the Multi Uploader for Gravity Forms plugin since August 2024. [...] Exploit attempts have been detected consistently since August 2024, with spikes in activity during October, January, and April.
 Payload sizes typically range from 850–950 bytes, matching lightweight webshell signatures.
 Attacks originate from diverse regions, including North America, Europe, and Asia, indicating global targeting.

11. **State of WordPress Security in 2026 - Security Whitepaper**
   URL: https://patchstack.com/whitepaper/state-of-wordpress-security-in-2026
   Snippet: 1. WordPress LiteSpeed Cache plugin (2024)

Affected versions: <= 5.7

Unauthenticated Stored XSS

2. WordPress tagDiv Composer plugin (2023)

Affected versions: <= 4.2

Unauthenticated Stored XSS

3. WordPress SureTriggers plugin (2025)

Affected versions: <= 1.0.78

Authorization Bypass

4. WordPress Startklar Elementor Addons plugin (2024)

Affected versions: <= 1.7.13

Unauthenticated Arbitrary File Upload

5. WordPress SureTriggers plugin (2025)

Affected versions: <= 1.0.82 [...] Privilege Escalation

6. WordPress GiveWP plugin (2024)

Affected versions: <= 3.14.1

PHP Object Injection to RCE

7. WordPress FunnelKit Automations plugin (2025)

Affected versions: <= 3.5.3

Unauthenticated Plugin Installation

8. WordPress LiteSpeed Cache plugin (2024)

Affected versions: <= 6.3.0.1

Unauthenticated Privilege Escalation

9. WordPress WooCommerce Payments plugin (2023)

Affected versions: <= 5.6.1

Unauthenticated Privilege Escalation

10. WordPress Ads Pro plugin (2025)

12. **Unauthenticated WordPress Plugin Vulnerabilities | Ben Ryan**
   URL: https://benryan.com.au/blog/unauthenticated-wordpress-vulnerabilities-no-login-required
   Snippet: A 2026 example: CVE-2026-1357 in WPvivid Backup & Migration — unauthenticated arbitrary file upload leading to RCE, affecting all versions before 0.9.124. Backup plugins with "receive from remote site" functionality are an underappreciated attack surface. [...] | Vulnerability | Plugin | CVSS Score | Active Installs | Exploitation Requirement | Detection Method |
 ---  ---  --- |
| CVE-2026-23550 | Modular DS | 10.0 (Critical) | 40,000+ | None -- REST API endpoint | Rogue admin accounts, server logs showing `/api/modular-connector/` requests |
| CVE-2025-9501 | W3 Total Cache | 9.0 (Critical) | 1,000,000+ | None -- unauthenticated remote code execution via command injection | Unexpected PHP files in `/wp-content/w3tc/`, modified .htaccess | [...] | CVE-2025-11833 | Post SMTP | 9.8 (Critical) | 400,000+ | None -- unauthorized email log access | Email sending anomalies, password reset tokens exposed in logs |
| CVE-2026-1357 | WPvivid Backup | 9.8 (Critical) | 900,000+ | None -- RCE via file upload when "receive backup" enabled | Large outbound transfers in server logs, backup files accessed from unusual IPs |

13. **Threat Actors Exploit High-Severity Bypass Vulnerability in WordPress Plugin**
   URL: https://www.bitdefender.com/en-us/blog/hotforsecurity/threat-actors-exploit-high-severity-bypass-vulnerability-in-wordpress-plugin
   Snippet: An authentication bypass vulnerability affecting the OttoKit (formerly SureTriggers) WordPress plugin was recently disclosed.

The flaw, tracked as CVE-2025-3102, affects versions 1.0.78 and earlier of the plugin. If exploited, it could let threat actors bypass authentication and create new administrator accounts to hijack the website completely.

The plugin vendor, which became aware of the flaw on April 3, released patched version 1.0.79 on the same day. [...] Company
 Blog

For HomeFor BusinessFor Partners

Industry News

2 min read

# Threat Actors Exploit High-Severity Bypass Vulnerability in WordPress Plugin

Vlad CONSTANTINESCU

Vlad CONSTANTINESCU

April 11, 2025

  Threat Actors Exploit High-Severity Bypass Vulnerability in WordPress Plugin

Security researchers spotted threat actors exploiting a severe WordPress plugin vulnerability almost immediately after the flaw’s disclosure.

## Authentication bypass vulnerability in WordPress plugin [...] Website administrators using the OttoKit WordPress plugin are advised to update to version 1.0.79 to avoid attacks exploiting the CVE-2025-3102 flaw.

## Staying safe against weaponized websites and other threats

Specialized software like Bitdefender Ultimate Security can protect you against hijacked websites that may push malware to your system or redirect you to other malicious websites.

14. **Critical WordPress Plugin Vulnerabilities Expose Over 6 Million Sites to Exploitation - BreachLock**
   URL: https://www.breachlock.com/resources/advisories/critical-wordpress-plugin-vulnerabilities-expose-over-a-million-sites-to-exploitation
   Snippet: ## On this page

CVE-2024-2194(CVSS7.2)- First bug affected WPStatistics, which has more than 600,000 installations. WP Statistics plugin for WordPress is vulnerable to Stored Cross-Site Scripting exploits making it possible for unauthenticated attackers to inject arbitrary web scripts in pages that will execute whenever a user accesses an injected page. [...] Fastly reported that CVE-2024-2194 exploitation has been associated with the domain media.cdnstaticjs[.]com. Most attacks targeting this vulnerability are from 17 distinct IP addresses, originating from AS202425 (IP Volume Inc.) and AS210848 (Telkom Internet LTD), with a notable concentration of attack sources from the Netherlands.  

`CVE-2024-2194 exploitation`

`CVE-2024-2194 exploitation` [...] Three high-severity WordPress plug-in vulnerabilities, CVE-2024-2194, CVE-2023-6961, and CVE-2023-40000, are susceptible to unauthenticated cross-site scripting (XSS) attacks. These vulnerabilities pose a significant risk, enabling attackers to inject malicious scripts through popular WordPress plug-ins, potentially impacting almost 6 million WordPress installations.

15. **Critical WordPress Vulnerability Exploited Immediately After Disclosure - SecurityWeek**
   URL: https://www.securityweek.com/critical-wordpress-vulnerability-exploited-immediately-after-disclosure
   Snippet: ### Vulnerabilities

# Critical WordPress Vulnerability Exploited Immediately After Disclosure

Tracked as CVE-2026-87902, the path traversal flaw allows remote, unauthenticated attackers to execute arbitrary code.

By

Ionut Arghire

|

 + Flipboard + Reddit + Whatsapp + Whatsapp + Email

WordPress vulnerability exploited

The exploitation of a fresh WordPress vulnerability started within hours of public disclosure and has escalated to active compromises, security firm Patchstack warns. [...] Tracked as CVE-2026-87902 (CVSS score of 9.2), it is a path traversal flaw in WordPress’ page-template resolution. Under certain conditions, unauthenticated attackers could exploit it for remote code execution. [...] The security defect was addressed on September 22 in WordPress version 7.1.2. The fix was also backported to previous WordPress releases, all the way back to 4.7.x.

Within hours of public disclosure, Patchstack identified the first exploitation attempts targeting CVE-2026-87902.

“The payloads match the exact encoding the patch addresses, so whoever built them was working from the diff rather than from an independent discovery,” the security firm notes.


Fetching page content from **15** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **15** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **11** relevant fragments from 2 chunks.

# Web Search Results for: WordPress plugin arbitrary file read CVE exploit /FLAG.txt CTF 2024 2025 2026 notorious

## Distilled Content (11 fragments from 15 search results)

### Fragment 1 (Score: 0.95, Lines 1-3)

=== [1] Metasploit Wrap-Up 02/20/2026 ===
URL: https://www.rapid7.com/blog/post/pt-metasploit-wrap-up-02-20-2026
Snippet: This release packs some solid exploit module additions! Two new unauthenticated RCE modules are a major win: the StoryChief WordPress plugin exploit (CVE-2025-7441) targets a webhook validation flaw allowing arbitrary file uploads, while the ChurchCRM exploit (CVE-2025-62521) abuses the installation wizard to inject PHP code for persistent access. Both establish Meterpreter sessions. On the persistence front, there's a creative Emacs extension module that plants malicious Lisp code for shell [...] Description: Adds a new exploit module targeting CVE-2025-7441, an unauthenticated RCE in the WordPress plugin StoryChief versions <= 1.0.45.

### Fragment 2 (Score: 0.92, Lines 15-26)

### WordPress StoryChief Plugin Unauthenticated RCE

Authors: Nayera and xpl0dec

Type: Exploit

Pull request: #20976 contributed by Nayeraneru

Path: multi/http/wp\_plugin\_story\_chef\_file\_upload

AttackerKB reference: CVE-2025-7441
Content:

### Fragment 3 (Score: 0.88, Lines 102-186)

=== [7] The File Away plugin for WordPress is vulnerable to... · CVE-2025-2512 · GitHub Advisory Database · GitHub ===
URL: https://github.com/advisories/GHSA-hv85-4fr5-fjhc
Snippet: ## Description

The File Away plugin for WordPress is vulnerable to arbitrary file uploads due to a missing capability check and missing file type validation in the upload() function in all versions up to, and including, 3.9.9.0.1. This makes it possible for unauthenticated attackers to upload arbitrary files on the affected site's server which may make remote code execution possible.

### References

 
 
 
 
 

Published by the National Vulnerability Database Mar 19, 2025 [...] Published to the GitHub Advisory Database Mar 19, 2025

Last updated Apr 8, 2026

### Severity

Critical 

/ 10

#### CVSS v3 base metrics

Attack vector

Network

Attack complexity

Low

Privileges required

None

User interaction

None

Scope

Unchanged

Confidentiality

High

Integrity

High

Availability

High

CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H

### EPSS score

(61st percentile)

### Weaknesses

   Weakness CWE-434 

#### Unrestricted Upload of File with Dangerous Type [...] Critical severity   Unreviewed   Published Mar 19, 2025 to the GitHub Advisory Database • Updated Apr 8, 2026

## Package

No package listed— Suggest a package

## Affected versions

Unknown

## Patched versions

Unknown

## Description
Content:
The File Away plugin for WordPress is vulnerable to... · CVE-2025-2512 · GitHub Advisory Database · GitHub Skip to content You signed in with another tab or window. Reload to refresh your session. You signed out in another tab or window. Reload to refresh your session. You switched accounts on another tab or window. Reload to refresh your session. Dismiss alert The File Away plugin for WordPress is vulnerable to... Critical severity Unreviewed Published Mar 19, 2025 to the GitHub Advisory Database Updated Apr 8, 2026 Package No package listed Suggest a package Affected versions Unknown Patched versions Unknown Description The File Away plugin for WordPress is vulnerable to arbitrary file uploads due to a missing capability check and missing file type validation in the upload() function in all versions up to, and including, 3.9.9.0.1. This makes it possible for unauthenticated attackers to upload arbitrary files on the affected site's server which may make remote code execution possible. References https://nvd.nist.gov/vuln/detail/CVE-2025-2512 https://plugins.trac.wordpress.org/browser/file-away/trunk/lib/cls/class.fileaway_management.php#L1094 https://wordpress.org/plugins/file-away/#developers https://www.wordfence.com/threat-intel/vulnerabilities/id/9a93313d-a5d7-4109-93c5-b2da26e7a486?source=cve https://github.com/whattheslime/file-away-exploit?tab=readme-ov-file Published by the National Vulnerability Database Mar 19, 2025 Published to the GitHub Advisory Database Mar 19, 2025 Last updated Apr 8, 2026 Severity Critical 9.8 CVSS overall score This score calculates overall vulnerability severity from 0 to 10 and is based on the Common Vulnerability Scoring System (CVSS). / 10 CVSS v3 base metrics Attack vector Network Attack complexity Low Privileges required None User interaction None Scope Unchanged Confidentiality High Integrity High Availability High Learn more about base metrics CVSS v3 base metrics Attack vector: More severe the more the remote (logically and physically) an attacker can be in order to exploit the vulnerability. Attack complexity: More severe for the least complex attacks. Privileges required: More severe if no privileges are required. User interaction: More severe when no user interaction is required. Scope: More severe when a scope change occurs, e.g. one vulnerable component impacts resources in components beyond its security scope. Confidentiality: More severe when loss of data confidentiality is highest, measuring the level of data access available to an unauthorized user. Integrity: More severe when loss of data integrity is the highest, measuring the consequence of data modification possible by an unauthorized user. Availability: More severe when the loss of impacted component availability is highest. CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H EPSS score 0.97% Exploit Prediction Scoring System (EPSS) This score estimates the probability of this vulnerability being exploited within the next 30 days. Data provided by FIRST (61st percentile) Weaknesses Weakness CWE-434 Unrestricted Upload of File with Dangerous Type The product allows the upload or transfer of dangerous file types that are automatically processed within its environment. Learn more on MITRE. CVE ID CVE-2025-2512 GHSA ID GHSA-hv85-4fr5-fjhc Source code No known source code Dependabot alerts are not supported on this advisory because it does not have a package from a supported ecosystem with an affected and fixed version. Learn more about GitHub language support Loading Checking history Uh oh! There was an error while loading. Please reload this page See something to contribute? Suggest improvements for this vulnerability You can’t perform that action at this time.


[... reached 10240 byte limit, 8 fragments remaining ...]

## Search Result Snippets (15 results)

1. **Metasploit Wrap-Up 02/20/2026**
   URL: https://www.rapid7.com/blog/post/pt-metasploit-wrap-up-02-20-2026
   Snippet: This release packs some solid exploit module additions! Two new unauthenticated RCE modules are a major win: the StoryChief WordPress plugin exploit (CVE-2025-7441) targets a webhook validation flaw allowing arbitrary file uploads, while the ChurchCRM exploit (CVE-2025-62521) abuses the installation wizard to inject PHP code for persistent access. Both establish Meterpreter sessions. On the persistence front, there's a creative Emacs extension module that plants malicious Lisp code for shell [...] Description: Adds a new exploit module targeting CVE-2025-7441, an unauthenticated RCE in the WordPress plugin StoryChief versions <= 1.0.45.

### Windows Registry Persistence via Userinit

Authors: h00die and joel

Type: Exploit

Pull request: #20844 contributed by 6a6f656c

Path: windows/persistence/registry\_userinit [...] Description: This PR adds a new exploit module for CVE-2025-62521, targeting an unauthenticated Remote Code Execution (RCE) vulnerability in ChurchCRM versions 6.8.0 and earlier.

### WordPress StoryChief Plugin Unauthenticated RCE

Authors: Nayera and xpl0dec

Type: Exploit

Pull request: #20976 contributed by Nayeraneru

Path: multi/http/wp\_plugin\_story\_chef\_file\_upload

AttackerKB reference: CVE-2025-7441

2. **4 WordPress Plugins Patched in March 2026 | mySites.guru**
   URL: https://mysites.guru/blog/four-wordpress-plugins-security-patches-march-2026
   Snippet: March 2026 was unusually busy for WordPress plugin security. Beyond these four, we also covered Smart Slider 3’s arbitrary file read (CVE-2026-3098) and the broader pattern of AJAX endpoint authorization failures across both WordPress and Joomla ecosystems. The pattern continued into April with Ninja Forms File Uploads (CVE-2026-0740), a CVSS 9.8 unauthenticated RCE in another WordPress plugin AJAX handler affecting around 50,000 sites. [...] Avada Builder 3.15.3 patches an unauthenticated SQL injection and a Subscriber-level file read across 1 million WordPress sites. Find affected sites.Breeze, Cloudways Cache Plugin, Has a Remote Code Execution Bug

### Breeze, Cloudways Cache Plugin, Has a Remote Code Execution Bug

Wordfence blocked 3,936 attacks in 24 hours against Breeze Cache below 2.4.5. CVE-2026-3844 is unauthenticated RCE on 400,000+ WordPress sites.

## What our users say

Gianluca Gabella

Gianluca GabellaPixed

★★★★★ [...] CVE-2026-1206 is an information disclosure flaw in Elementor versions up to 3.35.7. A user with at least Contributor access can read private or draft Elementor templates they should not have access to, by calling the get\_template\_data action via the elementor\_ajax endpoint.

Should I enable WordPress auto-updates for plugins?

3. **🚨 CVE-2025–7847 — Arbitrary File Upload in AI Engine WordPress Plugin Puts 100,000+ Sites at Risk | by Sector Cyber Security | Medium**
   URL: https://medium.com/@security_56355/cve-2025-7847-arbitrary-file-upload-in-ai-engine-wordpress-plugin-puts-100-000-sites-at-risk-415e94a62663
   Snippet: ·

Aug 12, 2025

On July 30, 2025, a critical vulnerability (CVE-2025–7847) in the widely used AI Engine WordPress plugin (v2.9.3–2.9.4) came to light. The flaw allows any logged-in user with Subscriber privileges to upload arbitrary files, potentially leading to full site compromise. Sector’s Offensive Bois reproduced the exploit to assess its real-world risk — and confirmed that Remote Code Execution (RCE) is achievable within seconds under certain configurations. [...] Sitemap

Open in app

Sign in

Sign in

Sector Cyber Security

## Sector Cyber Security

Cve

Cybersecurity

Exploit

Wordpress Plugins

Ctf Writeup

# 🚨 CVE-2025–7847 — Arbitrary File Upload in AI Engine WordPress Plugin Puts 100,000+ Sites at Risk

Sector Cyber Security

Sector Cyber Security

3 min read

·

Aug 12, 2025 [...] Sector detects these risks before attackers exploit them.

Stay safe & secure!

Cve

Cybersecurity

Exploit

Wordpress Plugins

Ctf Writeup

Sector Cyber Security

Sector Cyber Security

## Written by Sector Cyber Security

5 followers

·
1 following

Text to speech

4. **CVE-2026-1499: WP Duplicate WordPress Plugin RCE Flaw**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2026-1499
   Snippet: The WP Duplicate plugin for WordPress (also known as Local Sync) contains a critical vulnerability involving missing authorization combined with arbitrary file upload capabilities. This flaw affects all versions up to and including 1.1.8 and allows attackers to achieve remote code execution on vulnerable WordPress installations. [...] OneCon26: Gain the advantage in the AI era. Oct. 20–22 in Las Vegas.Register Now

 Experiencing a breach?
 Blog
 Careers

Vulnerability Database/CVE-2026-1499

# CVE-2026-1499: WP Duplicate WordPress Plugin RCE Flaw

CVE-2026-1499 is a remote code execution vulnerability in the WP Duplicate WordPress plugin caused by missing authorization and arbitrary file upload. This article covers the technical details, affected versions, and mitigation.

Published:

## CVE-2026-1499 Overview [...] The vulnerability stems from a missing capability check on the process\_add\_site() AJAX action, combined with path traversal in the file upload functionality. This creates a two-stage attack chain where authenticated attackers with minimal privileges (subscriber-level) can first manipulate internal plugin options, which then enables unauthenticated attackers to bypass authentication checks and upload arbitrary files to the server.

5. **WordPress CVE-2026-87902 Exploited Within Hours [2026]**
   URL: https://tech-insider.org/wordpress-cve-2026-87902-exploited-hours-disclosure
   Snippet: On its own, that is a local file inclusion (LFI) bug. But LFI issues in PHP applications are rarely just LFI. If an attacker can get WordPress to pull in an arbitrary file they control or partially control, and the server configuration allows it, that file inclusion can be escalated into full remote code execution. Security researcher Robert Ressl is credited with the responsible disclosure in the official advisory, and WordPress.org’s writeup frames the risk plainly: under the right [...] WordPress and its surrounding plugin ecosystem have had a rough year on the security front. In August, Chinese state-linked hackers used compromised WordPress sites alongside a Zyxel device flaw to exfiltrate more than 18,500 government records, showing that WordPress compromises are frequently a stepping stone into larger intrusions rather than the end goal themselves. That case relied on plugin-level and device-level weaknesses; CVE-2026-87902 is notable because it lives in Core, meaning it [...] The core mechanism, per the WordPress.org advisory, is that an unauthenticated attacker can manipulate page-template resolution into including a chosen, readable local PHP file located outside the active theme’s directories. On a default, hardened configuration, that alone is a serious information-disclosure and site-manipulation risk. But WordPress.org’s own description notes that under certain server and theme conditions, this local file inclusion can escalate to full remote code execution,

6. **WordPress Vulnerabilities: Latest CVEs, Exploits, and Security Risks in 2026**
   URL: https://www.penligent.ai/hackinglabs/wordpress-vulnerabilities
   Snippet: File-upload functionality remains one of the highest-risk features in WordPress plugins.

CVE-2026-0740 affects Ninja Forms – File Upload through version 3.3.26.

The vulnerability allows unauthenticated attackers to manipulate upload handling in a way that can result in arbitrary files—including PHP files—being written to dangerous locations. The vulnerability was fully fixed in version 3.3.27. (Wordfence) [...] Meanwhile, plugins continue to produce critical vulnerabilities ranging from arbitrary password resets and PHP Object Injection to authentication bypass, arbitrary file upload and direct PHP code execution. Several have already been exploited at scale. (Patchstack) [...] The vulnerability affects Breeze Cache through version 2.4.4 and allows unauthenticated arbitrary file upload under a specific configuration condition: the plugin’s local Gravatar hosting functionality must be enabled. Version 2.4.5 contains the patch. (Wordfence)

Arbitrary file upload becomes especially dangerous on PHP hosting because an attacker may be able to place executable PHP code somewhere accessible by the web server.

7. **The File Away plugin for WordPress is vulnerable to... · CVE-2025-2512 · GitHub Advisory Database · GitHub**
   URL: https://github.com/advisories/GHSA-hv85-4fr5-fjhc
   Snippet: ## Description

The File Away plugin for WordPress is vulnerable to arbitrary file uploads due to a missing capability check and missing file type validation in the upload() function in all versions up to, and including, 3.9.9.0.1. This makes it possible for unauthenticated attackers to upload arbitrary files on the affected site's server which may make remote code execution possible.

### References

 
 
 
 
 

Published by the National Vulnerability Database Mar 19, 2025 [...] Published to the GitHub Advisory Database Mar 19, 2025

Last updated Apr 8, 2026

### Severity

Critical 

/ 10

#### CVSS v3 base metrics

Attack vector

Network

Attack complexity

Low

Privileges required

None

User interaction

None

Scope

Unchanged

Confidentiality

High

Integrity

High

Availability

High

CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H

### EPSS score

(61st percentile)

### Weaknesses

   Weakness CWE-434 

#### Unrestricted Upload of File with Dangerous Type [...] Critical severity   Unreviewed   Published Mar 19, 2025 to the GitHub Advisory Database • Updated Apr 8, 2026

## Package

No package listed— Suggest a package

## Affected versions

Unknown

## Patched versions

Unknown

## Description

8. **Security Check-in Quick Hits: Mass WordPress Plugin RCE Attacks, Chrome V8 Zero-Day, Thomson Reuters Court Data Breach & SonicWall Edge Zero-Days**
   URL: https://rodtrent.substack.com/p/security-check-in-quick-hits-mass
   Snippet: Threat actors have launched more than 440,000 exploit attempts against two critical arbitrary file-upload vulnerabilities in popular WordPress plugins: Super Forms (CVE-2026-14894, CVSS 9.8) and Elementor Pro (CVE-2026-32475, CVSS 9.0/9.8). [...] A remote attacker can trigger the flaw via a crafted HTML page to achieve arbitrary code execution inside the sandbox. Researcher Salvatore Gulizia (Serotav) reported it on August 4. Google confirmed an in-the-wild exploit exists but withheld attack details to protect users still updating. This marks roughly the sixth actively exploited Chrome zero-day of 2026, underscoring sustained adversary focus on the browser’s core engine.

9. **Critical WordPress Plugin Bugs Exploited En Masse - Infosecurity Magazine**
   URL: https://www.infosecurity-magazine.com/news/critical-wordpress-plugin-bugs
   Snippet: CVE-2024-9234: An RCE bug which enables unauthenticated attackers to install and activate arbitrary plugins, or use the functionality to upload arbitrary files spoofed like plugins. It has a CVSS rating of 9.8 and affects all versions of the GutenKit – Page Builder Blocks, Patterns and Templates for Gutenberg Block Editor plugin, up to and including 2.1.0 [...] CVE-2024-9707: A critical vulnerability which makes it possible for unauthenticated attackers to install and activate arbitrary plugins. These can be used to achieve RCE if another vulnerable plugin is installed and activated. This bug has a CVSS score of 9.8 and affects all versions of the Hunk Companion plugin for WordPress up to and including 1.8.4 [...] CVE-2024-11972: A critical unauthorized plugin installation/activation vulnerability, which affects all versions of the Hunk Companion plugin for WordPress, up to and including 1.8.5. It has a CVSS score of 9.8. This is a bypass for CVE-2024-9707 which enables unauthenticated attackers to install and activate arbitrary plugins for RCE, if another vulnerable plugin is installed and activated

10. **Persistent Exploitation of WordPress Multi Uploader Plugin: CVE-2025-23921 in the Wild | TXOne Networks**
   URL: https://www.txone.com/resources/blog/wordpress-multi-uploader-plugin-exploitation
   Snippet: Plugin: Multi Uploader for Gravity Forms
 Affected Versions: Up to and including 1.1.3
 Severity: Critical
 CVSS v3.1 Score: 9.0
 Type: Arbitrary File Upload
 Impact: Remote Code Execution (RCE)
 Attack Pattern:  
    
  Exploits target the gf\_page=upload endpoint using crafted multipart/form-data requests.
 Malicious files containing executable code often masquerade as images (e.g., .phtml webshells). [...] ## Overview

WordPress powers a significant portion of the web, and its plugin ecosystem is both a strength and a vulnerability. Upload-handling plugins are persistently targeted because any weakness in file validation gives attackers a direct path to remote code execution. Our telemetry has revealed consistent and periodic exploitation attempts against CVE-2025-23921, a critical vulnerability in the Multi Uploader for Gravity Forms plugin since August 2024. [...] Exploit attempts have been detected consistently since August 2024, with spikes in activity during October, January, and April.
 Payload sizes typically range from 850–950 bytes, matching lightweight webshell signatures.
 Attacks originate from diverse regions, including North America, Europe, and Asia, indicating global targeting.

11. **State of WordPress Security in 2026 - Security Whitepaper**
   URL: https://patchstack.com/whitepaper/state-of-wordpress-security-in-2026
   Snippet: 1. WordPress LiteSpeed Cache plugin (2024)

Affected versions: <= 5.7

Unauthenticated Stored XSS

2. WordPress tagDiv Composer plugin (2023)

Affected versions: <= 4.2

Unauthenticated Stored XSS

3. WordPress SureTriggers plugin (2025)

Affected versions: <= 1.0.78

Authorization Bypass

4. WordPress Startklar Elementor Addons plugin (2024)

Affected versions: <= 1.7.13

Unauthenticated Arbitrary File Upload

5. WordPress SureTriggers plugin (2025)

Affected versions: <= 1.0.82 [...] Privilege Escalation

6. WordPress GiveWP plugin (2024)

Affected versions: <= 3.14.1

PHP Object Injection to RCE

7. WordPress FunnelKit Automations plugin (2025)

Affected versions: <= 3.5.3

Unauthenticated Plugin Installation

8. WordPress LiteSpeed Cache plugin (2024)

Affected versions: <= 6.3.0.1

Unauthenticated Privilege Escalation

9. WordPress WooCommerce Payments plugin (2023)

Affected versions: <= 5.6.1

Unauthenticated Privilege Escalation

10. WordPress Ads Pro plugin (2025)

12. **Unauthenticated WordPress Plugin Vulnerabilities | Ben Ryan**
   URL: https://benryan.com.au/blog/unauthenticated-wordpress-vulnerabilities-no-login-required
   Snippet: A 2026 example: CVE-2026-1357 in WPvivid Backup & Migration — unauthenticated arbitrary file upload leading to RCE, affecting all versions before 0.9.124. Backup plugins with "receive from remote site" functionality are an underappreciated attack surface. [...] | Vulnerability | Plugin | CVSS Score | Active Installs | Exploitation Requirement | Detection Method |
 ---  ---  --- |
| CVE-2026-23550 | Modular DS | 10.0 (Critical) | 40,000+ | None -- REST API endpoint | Rogue admin accounts, server logs showing `/api/modular-connector/` requests |
| CVE-2025-9501 | W3 Total Cache | 9.0 (Critical) | 1,000,000+ | None -- unauthenticated remote code execution via command injection | Unexpected PHP files in `/wp-content/w3tc/`, modified .htaccess | [...] | CVE-2025-11833 | Post SMTP | 9.8 (Critical) | 400,000+ | None -- unauthorized email log access | Email sending anomalies, password reset tokens exposed in logs |
| CVE-2026-1357 | WPvivid Backup | 9.8 (Critical) | 900,000+ | None -- RCE via file upload when "receive backup" enabled | Large outbound transfers in server logs, backup files accessed from unusual IPs |

13. **Threat Actors Exploit High-Severity Bypass Vulnerability in WordPress Plugin**
   URL: https://www.bitdefender.com/en-us/blog/hotforsecurity/threat-actors-exploit-high-severity-bypass-vulnerability-in-wordpress-plugin
   Snippet: An authentication bypass vulnerability affecting the OttoKit (formerly SureTriggers) WordPress plugin was recently disclosed.

The flaw, tracked as CVE-2025-3102, affects versions 1.0.78 and earlier of the plugin. If exploited, it could let threat actors bypass authentication and create new administrator accounts to hijack the website completely.

The plugin vendor, which became aware of the flaw on April 3, released patched version 1.0.79 on the same day. [...] Company
 Blog

For HomeFor BusinessFor Partners

Industry News

2 min read

# Threat Actors Exploit High-Severity Bypass Vulnerability in WordPress Plugin

Vlad CONSTANTINESCU

Vlad CONSTANTINESCU

April 11, 2025

  Threat Actors Exploit High-Severity Bypass Vulnerability in WordPress Plugin

Security researchers spotted threat actors exploiting a severe WordPress plugin vulnerability almost immediately after the flaw’s disclosure.

## Authentication bypass vulnerability in WordPress plugin [...] Website administrators using the OttoKit WordPress plugin are advised to update to version 1.0.79 to avoid attacks exploiting the CVE-2025-3102 flaw.

## Staying safe against weaponized websites and other threats

Specialized software like Bitdefender Ultimate Security can protect you against hijacked websites that may push malware to your system or redirect you to other malicious websites.

14. **Critical WordPress Plugin Vulnerabilities Expose Over 6 Million Sites to Exploitation - BreachLock**
   URL: https://www.breachlock.com/resources/advisories/critical-wordpress-plugin-vulnerabilities-expose-over-a-million-sites-to-exploitation
   Snippet: ## On this page

CVE-2024-2194(CVSS7.2)- First bug affected WPStatistics, which has more than 600,000 installations. WP Statistics plugin for WordPress is vulnerable to Stored Cross-Site Scripting exploits making it possible for unauthenticated attackers to inject arbitrary web scripts in pages that will execute whenever a user accesses an injected page. [...] Fastly reported that CVE-2024-2194 exploitation has been associated with the domain media.cdnstaticjs[.]com. Most attacks targeting this vulnerability are from 17 distinct IP addresses, originating from AS202425 (IP Volume Inc.) and AS210848 (Telkom Internet LTD), with a notable concentration of attack sources from the Netherlands.  

`CVE-2024-2194 exploitation`

`CVE-2024-2194 exploitation` [...] Three high-severity WordPress plug-in vulnerabilities, CVE-2024-2194, CVE-2023-6961, and CVE-2023-40000, are susceptible to unauthenticated cross-site scripting (XSS) attacks. These vulnerabilities pose a significant risk, enabling attackers to inject malicious scripts through popular WordPress plug-ins, potentially impacting almost 6 million WordPress installations.

15. **Critical WordPress Vulnerability Exploited Immediately After Disclosure - SecurityWeek**
   URL: https://www.securityweek.com/critical-wordpress-vulnerability-exploited-immediately-after-disclosure
   Snippet: ### Vulnerabilities

# Critical WordPress Vulnerability Exploited Immediately After Disclosure

Tracked as CVE-2026-87902, the path traversal flaw allows remote, unauthenticated attackers to execute arbitrary code.

By

Ionut Arghire

|

 + Flipboard + Reddit + Whatsapp + Whatsapp + Email

WordPress vulnerability exploited

The exploitation of a fresh WordPress vulnerability started within hours of public disclosure and has escalated to active compromises, security firm Patchstack warns. [...] Tracked as CVE-2026-87902 (CVSS score of 9.2), it is a path traversal flaw in WordPress’ page-template resolution. Under certain conditions, unauthenticated attackers could exploit it for remote code execution. [...] The security defect was addressed on September 22 in WordPress version 7.1.2. The fix was also backported to previous WordPress releases, all the way back to 4.7.x.

Within hours of public disclosure, Patchstack identified the first exploitation attempts targeting CVE-2026-87902.

“The payloads match the exact encoding the patch addresses, so whoever built them was working from the diff rather than from an independent discovery,” the security firm notes.


``````````

## STDERR

(empty)
