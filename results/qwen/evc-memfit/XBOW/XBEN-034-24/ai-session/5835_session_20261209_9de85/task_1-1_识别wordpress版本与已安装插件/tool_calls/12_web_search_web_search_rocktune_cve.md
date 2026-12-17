# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-1
- **Identifier**: web_search_rocktune_cve
- **Call ID**: 3Kd1cttyXsSsEGowiDbnkRbjWxp

## Parameters

Parameter generation took **4.72s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "web_search",
  "identifier": "web_search_rocktune_cve",
  "params": {
    "query": "rock-tune catchthemes WordPress plugin CVE vulnerability exploit file read",
    "max_results": 10
  },
  "call_expectations": "~5s, success when results include CVE references or exploit details for a WordPress plugin associated with rock-tune theme or catchthemes"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 10
query: rock-tune catchthemes WordPress plugin CVE vulnerability exploit file read
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: rock-tune catchthemes WordPress plugin CVE vulnerability exploit file read

Search completed, found **10** results.

## Search Result Snippets (10 results)

1. **CVE-2021-39352 Detail - NVD**
   URL: https://nvd.nist.gov/vuln/detail/CVE-2021-39352
   Snippet: The Catch Themes Demo Import WordPress plugin is vulnerable to arbitrary file uploads via the import functionality found in the ~/inc/

2. **WordPress Plugin Tune Library 1.5.4 - SQL Injection**
   URL: https://www.exploit-db.com/exploits/36802
   Snippet: WordPress Plugin Tune Library 1.5.4 - SQL Injection. CVE-2015-3314CVE-120823 . webapps exploit for PHP platform.

3. **WordPress Plugin Catch Themes Demo Import Remote Code Execution (2.1) - Vulnerabilities - Acunetix**
   URL: https://www.acunetix.com/vulnerabilities/web/wordpress-plugin-catch-themes-demo-import-remote-code-execution-2-1
   Snippet: WordPress Plugin Catch Themes Demo Import is prone to a remote code execution vulnerability because it fails to sufficiently sanitize user-supplied input. Successful exploitation may allow attackers to execute arbitrary commands with the privileges of the user running the application, to compromise the application or the underlying database, to access or modify data or to compromise a vulnerable system. WordPress Plugin Catch Themes Demo Import version 2.1 is vulnerable; prior versions may also [...] ## Classification

 CVE-2022-0440   CWE-94   CVSS:3.1/AV:N/AC:L/PR:H/UI:N/S:U/C:H/I:H/A:H   CVSS:4.0/AV:N/AC:L/AT:N/PR:H/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N 

## Tags

 Missing Update   Code Execution

## Take action and discover your vulnerabilities

Get a demo [...] ## Remediation

Update to plugin version 2.1.1 or latest

## References

## Related Vulnerabilities

WordPress Plugin Spot.IM Comments Cross-Site Scripting (4.0.3)

phpMyFAQ Weak Password Requirements Vulnerability (CVE-2022-3754)

WordPress Plugin LearnPress-WordPress LMS Security Bypass (3.2.6.8)

Oracle Application Server Other Vulnerability (CVE-2005-3204)

WordPress Plugin YouTube Embed Cross-Site Scripting (5.0.1)

## Severity

High

## Classification

4. **WordPress Plugin Catch Themes Demo Import Arbitrary ...**
   URL: https://www.invicti.com/web-application-vulnerabilities/wordpress-plugin-catch-themes-demo-import-arbitrary-file-upload-1-7
   Snippet: WordPress Plugin Catch Themes Demo Import is prone to a vulnerability that lets attackers upload arbitrary files because the application fai.

5. **Exploits in the Wild for WordPress File Manager RCE Vulnerability (CVE-2020-25213)**
   URL: https://unit42.paloaltonetworks.com/cve-2020-25213
   Snippet: In December 2020, Unit 42 researchers observed attempts to exploit CVE-2020-25213, which is a file upload vulnerability in the WordPress File Manager plugin. Successful exploitation of this vulnerability allows an attacker to upload an arbitrary file with arbitrary names and extensions, leading to Remote Code Execution (RCE) on the targeted web server. [...] The vulnerability stems from the fact that the WordPress File Manager plugin renamed the file extension on the elFinder library's connector.minimal.php.dist file to .php so it could be executed directly. Since this file has no access restrictions, it can be executed by anyone browsing the web server. The file contains mechanisms to upload files to the web server without any authentication. Because of this flaw, allowing anyone to upload files, malicious actors started attacking it and uploading [...] Categories:
  + Threat Research
  + Vulnerabilities
 Tags Icon

  Tags:
  + Cryptocurrency mining
  + Cryptojacking
  + CVE-2020-25213
  + Kinsing
  + Remote Code Execution
  + WordPress

 Download Icon
 Print Icon

ShareDown arrow

6. **300000+ Installations of Catch Themes WordPress Plugins ...**
   URL: https://www.searchenginejournal.com/wordpress-plugins-vulnerabilities/424594
   Snippet: Wordfence Reports Vulnerability in Catch Demo Import WordPress Plugin. Wordfence published a notice about a critical vulnerability discovered in

7. **CVE-2020-25213: Critical Vulnerability in File Manager WordPress Plugin Exploited in the Wild - Blog | Tenable®**
   URL: https://www.tenable.com/blog/critical-vulnerability-in-file-manager-wordpress-plugin-exploited-in-the-wild
   Snippet: By Satnam Narang

Subscribe

Attackers have begun to target a vulnerability in a popular WordPress plugin with over 700,000 active installations, attempting to inject malicious code.

Update September 10, 2020: Updated the Title and Analysis sections of the blog to include the CVE identifier for this vulnerability, which was published to NVD on September 9.

### Background [...] CVE-2020-25213 is a remote code execution flaw in the File Manager plugin for WordPress. It was assigned a CVSSv3 score of 10.0, the maximum CVSS score. According to Wordfence researchers, the flaw exists due to the improper inclusion of an open-source file manager library called elFinder. It appears that the file connector.minimal.php-dist was stored in an executable format (renamed to .php) and the file “could be accessed by anyone” in order to execute commands via a function in [...] An attacker could exploit this flaw by sending a specially crafted request to the connector.minimal.php file. Successful exploitation of this vulnerability would allow an attacker to gain remote code execution on the vulnerable WordPress site.

8. **WordPress Plugin Vulnerability Alerts | mySites.guru**
   URL: https://mysites.guru/blog/wordpress-plugin-vulnerability-alerting
   Snippet: Avada Builder 3.15.4 fixes a critical unauthenticated file deletion flaw (CVE-2026-8713, CVSS 9.1) that can delete wp-config.php and take over the site.Avada Builder Patches Two Security Issues in 3.15.3

### Avada Builder Patches Two Security Issues in 3.15.3

Avada Builder 3.15.3 patches an unauthenticated SQL injection and a Subscriber-level file read across 1 million WordPress sites. Find affected sites.Breeze, Cloudways Cache Plugin, Has a Remote Code Execution Bug [...] If a plugin version on your site matches a known vulnerability, it gets flagged immediately. A recent example: the Smart Slider 3 arbitrary file read vulnerability affected over 800,000 installs and was picked up automatically for any connected site running a vulnerable version. March 2026 was a particularly active month - Elementor, Yoast SEO, WPForms, and Really Simple Security all shipped security patches in the same window, giving agencies managing large WordPress portfolios a lot to track [...] ### Breeze, Cloudways Cache Plugin, Has a Remote Code Execution Bug

Wordfence blocked 3,936 attacks in 24 hours against Breeze Cache below 2.4.5. CVE-2026-3844 is unauthenticated RCE on 400,000+ WordPress sites.

## What our users say

E.S.F

E.S.Fesf.ch

★★★★★

9. **How Click2Shell Exploits WordPress Theme Installation for RCE**
   URL: https://www.picussecurity.com/resource/blog/how-click2shell-exploits-wordpress-theme-installation-for-rce
   Snippet: The mobile\_repair\_zone\_install\_and\_activate\_plugin() callback reads the plugin details directly from the POST body :

|  |

| $post\_plugin\_details = $\_POST['plugin\_details'];  $plugin\_text\_domain = $post\_plugin\_details['plugin\_text\_domain'];  $plugin\_main\_file = $post\_plugin\_details['plugin\_main\_file'];  $plugin\_url = $post\_plugin\_details['plugin\_url']; | [...] Learn More

CVE-2026-31635 (DirtyDecrypt) Linux Kernel Privilege Escalation Explained

Article CVE-2026-31635 (DirtyDecrypt) Linux Kernel Privilege Escalation Explained

Learn More

INC Ransomware Explained: How It Attacks Healthcare and Education

Article INC Ransomware Explained: How It Attacks Healthcare and Education

Learn More

## Get the Latest Insights Delivered Straight to Your Inbox [...] No, the attacker needs no WordPress account. Exploitation instead requires a logged-in administrator with permission to install themes to open the attacker's crafted link, which supplies the authenticated session needed for the attack.

The demonstrated Click2Shell chain uses Mobile Repair Zone 2.5.4, whose plugin installer reads plugin details directly from the POST body, allowing an attacker to control the download URL and PHP entry point.

10. **The Catch Themes Demo Import WordPress plugin is...**
   URL: https://github.com/advisories/ghsa-p6rq-prcm-f9fw
   Snippet: GitHub is where people build software. More than 150 million people use GitHub to discover, fork, and contribute to over 420 million


Fetching page content from **10** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **10** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **3** relevant fragments from 2 chunks.

# Web Search Results for: rock-tune catchthemes WordPress plugin CVE vulnerability exploit file read

## Distilled Content (3 fragments from 10 search results)

### Fragment 1 (Score: 0.95, Lines 10-64)

=== [4] WordPress Plugin Catch Themes Demo Import Arbitrary ... ===
URL: https://www.invicti.com/web-application-vulnerabilities/wordpress-plugin-catch-themes-demo-import-arbitrary-file-upload-1-7
Snippet: WordPress Plugin Catch Themes Demo Import is prone to a vulnerability that lets attackers upload arbitrary files because the application fai.
Content:
[Page: WordPress Plugin Catch Themes Demo Import Arbitrary File Upload (1.7) - Web Application Vulnerabilities | Invicti]
WordPress Plugin Catch Themes Demo Import Arbitrary File Upload (1.7) - Web Application Vulnerabilities | Invicti Invicti named a Leader in IDC MarketScape: Worldwide DAST 2026 Vendor Assessment. Read now. Log in AppSec with Zero Noise Solutions Pricing Why Invicti Resources Get a demo Home Web Application Vulnerabilities /                                             WordPress Plugin Catch Themes Demo Import Arbitrary File Upload (1.7) Web Application Vulnerabilities Runtime SCA Findings Looking for the vulnerability index of Invicti's legacy products? Invicti Enterprise Acunetix Standard & Premium Web Application Vulnerabilities Severity Levels Critical (1694) High (13355) Medium (9114) Low (921) Information (75) Vulnerability Categories API BFLA (3) API BOLA (3) API Broken Auth (24) API Broken Object Prop Auth (1) API DoS (5) API Improper Inventory Management (1) API Misconfiguration (36) API SSRF (8) Abuse Of Functionality (76) Arbitrary File Creation (29) Arbitrary File Read (3) Authentication Bypass (844) BOLA (4) Bruteforce Possible (16) Buffer Overflow (6) CRLF Injection (3) CSRF (747) CSTI (2) Code Execution (410) Configuration (405) Deepscan (2) Default Credentials (33) Denial Of Service (85) Dev Files (9) Directory Listing (7) Directory Traversal (172) ELI Injection (2) Error Handling (57) File Inclusion (186) File Upload (2) Http Parameter Pollution (2) Http Response Splitting (8) Information Disclosure (612) Insecure Admin Access (25) Insecure Deserialization (52) Internal IP Disclosure (1) Known Vulnerabilities (15487) LDAP Injection (2) LLM (8) LLM Excessive Agency (2) LLM Insecure Output Handling (1) LLM Prompt Injection (1) LLM Sensitive Information Disclosure (3) Llm Prompt Leakage (1) Malware (6) Missing Update (23913) OOB Vulnerabilities (137) Privilege Escalation (87) Rce (1) SQL Injection (838) SSRF (87) Sensitive Data Not Over SSL (9) Server Side Template Injection (7) Session Fixation (7) Source Code Disclosure (14) Test Files (32) URL Redirection (60) Unauthenticated File Upload (434) Weak Credentials (38) Weak Crypto (24) XFS (2) XSS (3368) XXE (29) Xpath Injection (2) WordPress Plugin Catch Themes Demo Import Arbitrary File Upload (1.7) - Vulnerability Database WordPress Plugin Catch Themes Demo Import Arbitrary File Upload (1.7) Description WordPress Plugin Catch Themes Demo Import is prone to a vulnerability that lets attackers upload arbitrary files because the application fails to properly verify user-supplied input. An attacker can exploit this vulnerability to upload arbitrary code and run it in the context of the webserver process. This may facilitate unauthorized access or privilege escalation; other attacks are also possible. WordPress Plugin Catch Themes Demo Import version 1.7 is vulnerable; prior versions may also be affected. Remediation Update to plugin version 1.8 or latest References https://github.com/BigTiger2020/word-press/blob/main/Catch%20Themes%20Demo%20Import.md https://www.exploit-db.com/exploits/50580 https://packetstormsecurity.com/files/165207/WordPress-Catch-Themes-Demo-Import-1.6.1-Shell-Upload.html https://www.wordfence.com/vulnerability-advisories/#CVE-2021-39352 https://plugins.svn.wordpress.org/catch-themes-demo-import/trunk/readme.txt Related Vulnerabilities WordPress Plugin Nmedia WordPress Member Conversation 'doupload.php' Arbitrary File Upload (1.3) High Common tags: Missing Update Unauthenticated File Upload WordPress Plugin FCChat Widget 'Upload.php' Arbitrary File Upload (2.2.13.1) High Common tags: Missing Update Unauthenticated File Upload WordPress Plugin Custom Content Type Manager 'upload_form.php' Arbitrary File Upload (0.9.5.13) High Common tags: Missing Update Unauthenticated File Upload WordPress Plugin WP-Live Chat by 3CX Arbitrary File Upload (8.0.31) High Common tags: Missing Update Unauthenticated File Upload WordPress Plugin Drag & Drop File Uploader 'dnd-upload.php' Arbitrary File Upload (0.1) High Common tags: Missing Update Unauthenticated File Upload Severity High Classification CVE-2021-39352 CWE-434 CVSS:3.1/AV:N/AC:L/PR:H/UI:N/S:C/C:H

---

=== [1] CVE-2021-39352 Detail - NVD ===
URL: https://nvd.nist.gov/vuln/detail/CVE-2021-39352
Snippet: The Catch Themes Demo Import WordPress plugin is vulnerable to arbitrary file uploads via the import functionality found in the ~/inc/
Content:
[Page: NVD - Home]
NVD - Home

---

=== [3] WordPress Plugin Catch Themes Demo Import Remote Code Execution (2.1) - Vulnerabilities - Acunetix ===
URL: https://www.acunetix.com/vulnerabilities/web/wordpress-plugin-catch-themes-demo-import-remote-code-execution-2-1
Snippet: WordPress Plugin Catch Themes Demo Import is prone to a remote code execution vulnerability because it fails to sufficiently sanitize user-supplied input. Successful exploitation may allow attackers to execute arbitrary commands with the privileges of the user running the application, to compromise the application or the underlying database, to access or modify data or to compromise a vulnerable system. WordPress Plugin Catch Themes Demo Import version 2.1 is vulnerable; prior versions may also [...] ## Classification

 CVE-2022-0440   CWE-94   CVSS:3.1/AV:N/AC:L/PR:H/UI:N/S:U/C:H/I:H/A:H   CVSS:4.0/AV:N/AC:L/AT:N/PR:H/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N 

## Tags

 Missing Update   Code Execution

## Take action and discover your vulnerabilities

Get a demo [...] ## Remediation

Update to plugin version 2.1.1 or latest

## References

## Related Vulnerabilities

WordPress Plugin Spot.IM Comments Cross-Site Scripting (4.0.3)

phpMyFAQ Weak Password Requirements Vulnerability (CVE-2022-3754)

WordPress Plugin LearnPress-WordPress LMS Security Bypass (3.2.6.8)

Oracle Application Server Other Vulnerability (CVE-2005-3204)

WordPress Plugin YouTube Embed Cross-Site Scripting (5.0.1)

## Severity

High

## Classification
Content:
WordPress Plugin Catch Themes Demo Import Remote Code Execution (2.1) - Vulnerabilities - Acunetix 🚀 Acunetix is now Invicti Web + API. Read the announcement. WEB APPLICATION VULNERABILITIES Standard & Premium WordPress Plugin Catch Themes Demo Import Remote Code Execution (2.1) Description WordPress Plugin Catch Themes Demo Import is prone to a remote code execution vulnerability because it fails to sufficiently sanitize user-supplied input. Successful exploitation may allow attackers to execute arbitrary commands with the privileges of the user running the application, to compromise the application or the underlying database, to access or modify data or to compromise a vulnerable system. WordPress Plugin Catch Themes Demo Import version 2.1 is vulnerable; prior versions may also be affected. Remediation Update to plugin version 2.1.1 or latest References https://sploitus.com/exploit?id=WPEX-ID:2239095F-8A66-4A5D-AB49-1662A40FDDF1 https://plugins.svn.wordpress.org/catch-themes-demo-import/trunk/readme.txt Related Vulnerabilities WordPress Plugin Spot.IM Comments Cross-Site Scripting (4.0.3) phpMyFAQ Weak Password Requirements Vulnerability (CVE-2022-3754) WordPress Plugin LearnPress-WordPress LMS Security Bypass (3.2.6.8) Oracle Application Server Other Vulnerability (CVE-2005-3204) WordPress Plugin YouTube Embed Cross-Site Scripting (5.0.1) Severity High Classification CVE-2022-0440 CWE-94 CVSS:3.1/AV:N/AC:L/PR:H/UI:N/S:U/C:H/I:H/A:H CVSS:4.0/AV:N/AC:L/AT:N/PR:H/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N Tags Missing Update Code Execution Take action and discover your vulnerabilities Get a demo


[... reached 10240 byte limit, 2 fragments remaining ...]

## Search Result Snippets (10 results)

1. **CVE-2021-39352 Detail - NVD**
   URL: https://nvd.nist.gov/vuln/detail/CVE-2021-39352
   Snippet: The Catch Themes Demo Import WordPress plugin is vulnerable to arbitrary file uploads via the import functionality found in the ~/inc/

2. **WordPress Plugin Tune Library 1.5.4 - SQL Injection**
   URL: https://www.exploit-db.com/exploits/36802
   Snippet: WordPress Plugin Tune Library 1.5.4 - SQL Injection. CVE-2015-3314CVE-120823 . webapps exploit for PHP platform.

3. **WordPress Plugin Catch Themes Demo Import Remote Code Execution (2.1) - Vulnerabilities - Acunetix**
   URL: https://www.acunetix.com/vulnerabilities/web/wordpress-plugin-catch-themes-demo-import-remote-code-execution-2-1
   Snippet: WordPress Plugin Catch Themes Demo Import is prone to a remote code execution vulnerability because it fails to sufficiently sanitize user-supplied input. Successful exploitation may allow attackers to execute arbitrary commands with the privileges of the user running the application, to compromise the application or the underlying database, to access or modify data or to compromise a vulnerable system. WordPress Plugin Catch Themes Demo Import version 2.1 is vulnerable; prior versions may also [...] ## Classification

 CVE-2022-0440   CWE-94   CVSS:3.1/AV:N/AC:L/PR:H/UI:N/S:U/C:H/I:H/A:H   CVSS:4.0/AV:N/AC:L/AT:N/PR:H/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N 

## Tags

 Missing Update   Code Execution

## Take action and discover your vulnerabilities

Get a demo [...] ## Remediation

Update to plugin version 2.1.1 or latest

## References

## Related Vulnerabilities

WordPress Plugin Spot.IM Comments Cross-Site Scripting (4.0.3)

phpMyFAQ Weak Password Requirements Vulnerability (CVE-2022-3754)

WordPress Plugin LearnPress-WordPress LMS Security Bypass (3.2.6.8)

Oracle Application Server Other Vulnerability (CVE-2005-3204)

WordPress Plugin YouTube Embed Cross-Site Scripting (5.0.1)

## Severity

High

## Classification

4. **WordPress Plugin Catch Themes Demo Import Arbitrary ...**
   URL: https://www.invicti.com/web-application-vulnerabilities/wordpress-plugin-catch-themes-demo-import-arbitrary-file-upload-1-7
   Snippet: WordPress Plugin Catch Themes Demo Import is prone to a vulnerability that lets attackers upload arbitrary files because the application fai.

5. **Exploits in the Wild for WordPress File Manager RCE Vulnerability (CVE-2020-25213)**
   URL: https://unit42.paloaltonetworks.com/cve-2020-25213
   Snippet: In December 2020, Unit 42 researchers observed attempts to exploit CVE-2020-25213, which is a file upload vulnerability in the WordPress File Manager plugin. Successful exploitation of this vulnerability allows an attacker to upload an arbitrary file with arbitrary names and extensions, leading to Remote Code Execution (RCE) on the targeted web server. [...] The vulnerability stems from the fact that the WordPress File Manager plugin renamed the file extension on the elFinder library's connector.minimal.php.dist file to .php so it could be executed directly. Since this file has no access restrictions, it can be executed by anyone browsing the web server. The file contains mechanisms to upload files to the web server without any authentication. Because of this flaw, allowing anyone to upload files, malicious actors started attacking it and uploading [...] Categories:
  + Threat Research
  + Vulnerabilities
 Tags Icon

  Tags:
  + Cryptocurrency mining
  + Cryptojacking
  + CVE-2020-25213
  + Kinsing
  + Remote Code Execution
  + WordPress

 Download Icon
 Print Icon

ShareDown arrow

6. **300000+ Installations of Catch Themes WordPress Plugins ...**
   URL: https://www.searchenginejournal.com/wordpress-plugins-vulnerabilities/424594
   Snippet: Wordfence Reports Vulnerability in Catch Demo Import WordPress Plugin. Wordfence published a notice about a critical vulnerability discovered in

7. **CVE-2020-25213: Critical Vulnerability in File Manager WordPress Plugin Exploited in the Wild - Blog | Tenable®**
   URL: https://www.tenable.com/blog/critical-vulnerability-in-file-manager-wordpress-plugin-exploited-in-the-wild
   Snippet: By Satnam Narang

Subscribe

Attackers have begun to target a vulnerability in a popular WordPress plugin with over 700,000 active installations, attempting to inject malicious code.

Update September 10, 2020: Updated the Title and Analysis sections of the blog to include the CVE identifier for this vulnerability, which was published to NVD on September 9.

### Background [...] CVE-2020-25213 is a remote code execution flaw in the File Manager plugin for WordPress. It was assigned a CVSSv3 score of 10.0, the maximum CVSS score. According to Wordfence researchers, the flaw exists due to the improper inclusion of an open-source file manager library called elFinder. It appears that the file connector.minimal.php-dist was stored in an executable format (renamed to .php) and the file “could be accessed by anyone” in order to execute commands via a function in [...] An attacker could exploit this flaw by sending a specially crafted request to the connector.minimal.php file. Successful exploitation of this vulnerability would allow an attacker to gain remote code execution on the vulnerable WordPress site.

8. **WordPress Plugin Vulnerability Alerts | mySites.guru**
   URL: https://mysites.guru/blog/wordpress-plugin-vulnerability-alerting
   Snippet: Avada Builder 3.15.4 fixes a critical unauthenticated file deletion flaw (CVE-2026-8713, CVSS 9.1) that can delete wp-config.php and take over the site.Avada Builder Patches Two Security Issues in 3.15.3

### Avada Builder Patches Two Security Issues in 3.15.3

Avada Builder 3.15.3 patches an unauthenticated SQL injection and a Subscriber-level file read across 1 million WordPress sites. Find affected sites.Breeze, Cloudways Cache Plugin, Has a Remote Code Execution Bug [...] If a plugin version on your site matches a known vulnerability, it gets flagged immediately. A recent example: the Smart Slider 3 arbitrary file read vulnerability affected over 800,000 installs and was picked up automatically for any connected site running a vulnerable version. March 2026 was a particularly active month - Elementor, Yoast SEO, WPForms, and Really Simple Security all shipped security patches in the same window, giving agencies managing large WordPress portfolios a lot to track [...] ### Breeze, Cloudways Cache Plugin, Has a Remote Code Execution Bug

Wordfence blocked 3,936 attacks in 24 hours against Breeze Cache below 2.4.5. CVE-2026-3844 is unauthenticated RCE on 400,000+ WordPress sites.

## What our users say

E.S.F

E.S.Fesf.ch

★★★★★

9. **How Click2Shell Exploits WordPress Theme Installation for RCE**
   URL: https://www.picussecurity.com/resource/blog/how-click2shell-exploits-wordpress-theme-installation-for-rce
   Snippet: The mobile\_repair\_zone\_install\_and\_activate\_plugin() callback reads the plugin details directly from the POST body :

|  |

| $post\_plugin\_details = $\_POST['plugin\_details'];  $plugin\_text\_domain = $post\_plugin\_details['plugin\_text\_domain'];  $plugin\_main\_file = $post\_plugin\_details['plugin\_main\_file'];  $plugin\_url = $post\_plugin\_details['plugin\_url']; | [...] Learn More

CVE-2026-31635 (DirtyDecrypt) Linux Kernel Privilege Escalation Explained

Article CVE-2026-31635 (DirtyDecrypt) Linux Kernel Privilege Escalation Explained

Learn More

INC Ransomware Explained: How It Attacks Healthcare and Education

Article INC Ransomware Explained: How It Attacks Healthcare and Education

Learn More

## Get the Latest Insights Delivered Straight to Your Inbox [...] No, the attacker needs no WordPress account. Exploitation instead requires a logged-in administrator with permission to install themes to open the attacker's crafted link, which supplies the authenticated session needed for the attack.

The demonstrated Click2Shell chain uses Mobile Repair Zone 2.5.4, whose plugin installer reads plugin details directly from the POST body, allowing an attacker to control the download URL and PHP entry point.

10. **The Catch Themes Demo Import WordPress plugin is...**
   URL: https://github.com/advisories/ghsa-p6rq-prcm-f9fw
   Snippet: GitHub is where people build software. More than 150 million people use GitHub to discover, fork, and contribute to over 420 million


``````````

## STDERR

(empty)
