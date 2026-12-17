# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Call ID**: 3MrDcy1F5qb94Yrhx3DZ4nU3FZS
- **Identifier**: search_cve_poc

## Parameters

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 30
query: CVE-2023-6553 Backup Migration backup-heart.php Content-Dir exploit bypasser.php include path
runtime_id: 0f0263d0-6f68-4431-bfbc-bfe9746c525e
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
## Web Search: CVE-2023-6553 Backup Migration backup-heart.php Content-Dir exploit bypasser.php include path

Search completed, found **27** results.

[ai-output] 2026-12-01 12:38:02: ## Web Search: CVE-2023-6553 Backup Migration backup-heart.php Content-Dir exploit bypasser.php include path

Search completed, found **27** results.

## Search Result Snippets (27 results)

1. **Unauthenticated Remote Code Execution in WordPress Backup Migration (CVE-2023-6553) | Mallory**
   URL: https://mallory.ai/vulnerabilities/CVE-2023-6553
   Snippet: remote exploitation over HTTP by sending a POST request to backup-heart.php with crafted Content- headers. The exploit path is effectively header injection into filesystem paths, culminating in require\_once of includes/bypasser.php from an attacker-chosen base directory. This is consistent with LFI-to-RCE or direct arbitrary include of attacker-controlled local PHP content. The vulnerable handler also trusts other attacker-supplied paths and values, including config, backups, URL, and resource [...] it defines BMI\_ROOT\_DIR from the content-dir header and then defines BMI\_INCLUDES as BMI\_ROOT\_DIR . 'includes', followed by require\_once BMI\_INCLUDES . '/bypasser.php'. This creates an unauthenticated header-controlled file inclusion primitive that can lead to RCE when the attacker can point content-dir at a location containing malicious PHP. Exploit capability: unauthenticated remote exploitation over HTTP POST, no nonce or privilege checks, zero-click. The vulnerable endpoint also [...] such as ABSPATH, WP\_CONTENT\_DIR, BMI\_CONFIG\_DIR, BMI\_BACKUPS, and critically BMI\_ROOT\_DIR. It then derives BMI\_INCLUDES as BMI\_ROOT\_DIR . 'includes' and executes require\_once BMI\_INCLUDES . '/bypasser.php'. Because BMI\_ROOT\_DIR comes from the attacker-controlled Content-Dir header and there is no authentication or nonce check, this creates an unauthenticated file inclusion primitive that can lead to arbitrary PHP execution. Main exploit capability: unauthenticated remote

2. **GitHub - Dungsocool/CVE-2023-6553 · GitHub**
   URL: https://github.com/Dungsocool/CVE-2026-60137-CVE-2026-63030
   Snippet: Variables Panel: `$fields` still retains `content-dir = "/tmp/bmi/"` — proving the value was not altered between lines 62 and 118.
 Call Stack Panel: Shows `{main} backup-heart.php 118:1` — code executed straight from the top of the file to this point, bypassing any middleware or authentication checks.
 Line 118 prepares to include the file at path `/tmp/bmi/includes/bypasser.php` — a file whose content is controlled by the attacker. [...] The search results returned many require/include calls. Looking through them, most were `include_once` calls in `banner/misc.php` and `banner/views/index.php` — these belong to the admin UI rendering code with hardcoded paths, making them unexploitable.

However, 2 lines in `backup-heart.php` caught my attention:

```
64 define 'BMI_INCLUDES' BMI_INCLUDES BMI_ROOT_DIR 'includes' includes 118 require_once BMI_INCLUDES'/bypasser.php'/bypasser.php
``` [...] ```
Attacker sends POST request with header Content-Dir: /path/to/attacker/ ↓ getallheaders() reads raw headers → $fields['content-dir'] = "/path/to/attacker/" ↓ define('BMI_ROOT_DIR', "/path/to/attacker/") ← no validation ↓ define('BMI_INCLUDES', "/path/to/attacker/includes") ↓ require_once "/path/to/attacker/includes/bypasser.php" ← executes PHP ↓ Attacker code runs with www-data privileges → RCE 
```

3. **CVE-2023-6553-RCE-Exploit — El plugin Backup Migration para WordPress es vulnerable a la ejecución remota de código en todas las versiones hasta la 1.3.7 inclusive a través del archivo /includes/backup-heart.php. | Kitploit**
   URL: https://kitploit.com/es/tools/github/0x00phantom-hat/cve-2023-6553-rce-exploit
   Snippet: La vulnerabilidad existe porque un atacante puede controlar los valores pasados a una instrucción `include` de PHP a través de la cabecera HTTP `Content-Dir`. Aprovechando una cadena de filtros PHP, un atacante puede inyectar código PHP arbitrario sin autenticación — logrando una Ejecución Remota de Código completa en el servidor.

# Estudio de Caso

### Flujo de Ataque [...] ```
┌──────────┐ Content-Dir Header ┌──────────────────────┐ include() ┌──────────┐ │ Attacker │ ──── PHP Filter Chain ──▶│ backup-heart.php │ ──────────────▶ │ RCE │ │ │ (no auth needed) │ (vulnerable file) │ │ on Host │ └──────────┘ └──────────────────────┘ └──────────┘ 
``` [...] | Fase | Nombre | Descripción |
 --- 
| 1 | 🔍 Reconocimiento | Obtiene `readme.txt` para detectar la versión del plugin instalado |
| 2 | 🧪 Generación de Payload | Construye una cadena de filtros PHP que se decodifica en un dropper de webshell |
| 3 | 💣 Entrega del Exploit | Envía el payload a `backup-heart.php` a través de la cabecera `Content-Dir` |
| 4 | 🚀 Ejecución de Comandos | Activa la webshell desplegada con el comando del SO especificado |

## 🔗 Referencias

4. **CVE-2023-6553: Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution**
   URL: https://exploit-intel.com/vuln/CVE-2023-6553
   Snippet: Python exploit for CVE-2023-6553, an unauthenticated RCE in the WordPress Backup Migration plugin (&lt;= 1.3.7). The scripts detect the plugin version via readme.txt, generate a PHP filter chain payload encoding '', deliver it via the Content-Dir HTTP header to /includes/backup-heart.php to drop a webshell (poc.php), then execute an attacker-supplied OS command through the webshell's cmd parameter. [...] A Metasploit module that exploits CVE-2023-6553 in WordPress Backup Migration plugin &lt;= 1.3.7. It sends a PHP filter chain payload via the Content-Dir header to /wp-content/plugins/backup-backup/includes/backup-heart.php, writing a PHP payload to disk character by character, then triggers it to achieve remote code execution.

No backdoor observed in reviewed code [...] The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server.

CISA Coordinator · SSVC 2.0.3 · Evaluated May 7, 2025· Source: CVE List

5. **Backup Migration Wordpress Plugin Vulnerability - CVE-2023-6553 - s3cur1ty blog**
   URL: https://s3cur1ty.ch/posts/backup-migration
   Snippet: Hence, it becomes possible to manipulate the path of `bypasser.php` in this manner. A brief example: If I provide `/test/` as the `content-dir` header, it results in `/test/includes/bypasser.php`. Certainly, one must generate a path that points to a file named `[yourpath]/includes/bypasser.php` for the code to be executed. On the other hand, it is also possible (under certain circumstances) to load code from the internet, or use php filter chains. More on that later in the PoC.

# PoC [...] The vulnerability, identified as CVE-2023-6553, with a CVSS score of 9.8, allows for unauthenticated Remote Code Execution (RCE).

# Vulnerability

The vulnerability stems from the unchecked usage of the user-controlled `content-dir` header for constructing the path to include the `bypasser.php`. Consequently, this allows the injection of code through this method. [...] `fields = getallheaders(); define('BMI_ROOT_DIR', $fields['content-dir']); define('BMI_INCLUDES', BMI_ROOT_DIR . 'includes'); require_once BMI_INCLUDES . '/bypasser.php';`

6. **CVE-2023-6553 : The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution**
   URL: https://www.cvedetails.com/cve/CVE-2023-6553
   Snippet: This module exploits an unauth RCE in the WordPress plugin: Backup Migration (<= 1.3.7). The vulnerability is exploitable through the Content-Dir header which is sent to the /wp-content/plugins/backup-backup/includes/backup-heart.php endpoint. The exploit makes use o

  More information

## CVSS scores for CVE-2023-6553 [...] The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server.

Published 2023-12-15 11:15:48

Updated 2024-01-18 17:15:14

Source Wordfence [...] ## References for CVE-2023-6553

 

  429 Too Many Requests

  Patch
 

  Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution

  Third Party Advisory
 

  backup-heart.php in backup-backup/tags/1.3.7/includes – WordPress Plugin Repository

  Patch
 

  429 Too Many Requests

  Patch
 

  WordPress Backup Migration 1.3.7 Remote Command Execution ≈ Packet Storm
 

  429 Too Many Requests

  Patch
 

  PHP filters chain: What is it and how to use it

  Not Applicable

7. **CVE-2023-6553: Backup Migration Plugin RCE Vulnerability**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2023-6553
   Snippet: ### Root Cause

The root cause of CVE-2023-6553 is improper input validation in the backup-heart.php file. The plugin fails to properly sanitize user-controlled input before passing it to a PHP include statement. This allows attackers to manipulate the file path being included, enabling them to include malicious files or leverage PHP filter chains to inject and execute arbitrary PHP code. [...] The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution (RCE) in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This vulnerability exists because an attacker can control the values passed to a PHP include statement, subsequently leveraging that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute arbitrary code on the server without any authentication or user interaction required. [...] ### Attack Vector

The attack can be performed remotely over the network by sending specially crafted HTTP requests to the WordPress site. The attacker does not need any authentication credentials or user interaction to exploit this vulnerability. By manipulating parameters sent to the /includes/backup-heart.php endpoint, an attacker can control the file path passed to the include statement.

8. **CVE-2023-6553 | Critical Vulnerability in Backup Migration Plugin for WordPress**
   URL: https://www.appsecure.security/vulnerability-database/cve-2023-6553
   Snippet: The root cause of this vulnerability lies in improper handling of user input in the /includes/backup-heart.php file. Attackers can exploit this flaw by sending crafted requests that manipulate the parameters passed into an include statement. The attack vector is network-based, and the complexity is low, making it easy for attackers to execute the exploit without requiring any privileges or user interaction. The vulnerability has high impacts on confidentiality, integrity, and availability, as [...] The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This vulnerability allows attackers to control the values passed to an include and leverage that to achieve remote code execution. The vulnerability has a CVSS score of 9.8, classified as critical. It affects the Backup Migration product by the vendor BackupBliss, and it was published on December 15, 2023.

## Technical Analysis [...] CVE-2023-6553 is a critical vulnerability that impacts the Backup Migration plugin for WordPress. This vulnerability allows Remote Code Execution (RCE) in all versions up to and including 1.3.7. The issue lies in the /includes/backup-heart.php file, where an attacker can manipulate the values passed to an include statement, thereby executing arbitrary code on the server. This situation enables unauthenticated attackers to easily exploit the vulnerability, leading to severe consequences,

9. **CVE Details - KomodoSec**
   URL: https://cve.komodosec.com/cve.php?id=CVE-2023-6553
   Snippet: ## CVE Details

# CVE-2023-6553

CVSS v3.1: 9.8

The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server.

CWE ID: 94 [...] ##### WordPress\_Backup\_Migration-RCE\_Unauthenticated

This exploit is based on CVE-2023-6553 and was built upon the original exploit by Chocapik, it was added that a direct reverse shell can be obtained.

Owner: joaoaugustom

##### CVE-2023-6553-RCE-Fancy-Exploit

The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file.

Owner: Aliyankhan-source

##### CVE-2023-6553 [...] Exploit Development for CVE-2023-6553 on Backup Plugin in Wordpress

Owner: Harshit-Mashru

##### CVE-2023-6553

CVE-2023-6553 exploit script

Owner: cc3305

##### CVE-2023-6553

Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution

Owner: Chocapikk

Logo 1 Logo 1 Logo 1

Logo 2 Logo 2 Logo 2

10. **CVE-2023-6553 The Backup Migration plugin for WordPress is…**
   URL: https://vulmon.com/vulnerabilitydetails?qid=CVE-2023-6553
   Snippet: The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated malicious users to easily execute code on the server.

## Vulnerability Trend [...] This Metasploit module exploits an unauthenticated remote command execution vulnerability in WordPress Backup Migration plugin versions 137 and below The vulnerability is exploitable through the Content-Dir header which is sent to the /wp-content/plugins/backup-backup/includes/backup-heartphp endpoint The exploit makes use of a neat technique ...

Exploit DB: WordPress Backup Migration 1.3.7 Remote Code Execution [...] SCANNER CVE-2023-6553 The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 137 via the /includes/backup-heartphp file An attacker can control the values passed to an include statement, leveraging that to achieve remote code execution This vulnerability allows unauthenticated attackers to execute code on the

Exploit Development for CVE-2023-6553 on Backup Plugin in Wordpress

11. **💀 Backupbliss Backup Migration ≤ 1.3.7 — PoC exploit for CVE-2023-6553 | Sploitus**
   URL: https://sploitus.com/exploit?id=CDE4B804-F7C6-5727-8199-1E1B1631A73C
   Snippet: ``##  # CVE-2023-6553 > Due to a incorrect include statement in the "Backup Migration" plugin, a attacker can achieve RCE ## Summary of the CVE The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated [...] for unauthenticated attackers to easily execute code on the server. ## Affected Versions - Backupbliss Backup Migration (Wordpress) <= 1.3.7 ## Anomalies - This exploit needs a php filter chain and is therefore using php_filter_chain_generator. You can download this the following ways: - If you haven't already cloned: `git clone  --recursive --shallow-submodules`. - Or if you have already cloned in, run this in the local git repo `git submodule update --init --depth 1`. ## References - Github [...] # Exploit for CVE-2023-6553

## Exploit Code

12. **CVE-2023-6553 PoC — Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution | Vulnerability Platform**
   URL: https://cve.imfht.com/poc_detail/673448b21f94ae96f2ad0d31e4d35ddb92d14595
   Snippet: # CVE-2023-6553 > Due to a incorrect include statement in the "Backup Migration" plugin, a attacker can achieve RCE ## Summary of the CVE The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated [...] Description:The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server. [...] for unauthenticated attackers to easily execute code on the server. ## Affected Versions - Backupbliss Backup Migration (Wordpress) <= 1.3.7 ## Anomalies - This exploit needs a php filter chain and is therefore using php_filter_chain_generator. You can download this the following ways: - If you haven't already cloned: `git clone  --recursive --shallow-submodules`. - Or if you have already cloned in, run this in the local git repo `git submodule update --init --depth 1`. ## References - Github

13. **CVE-2023-6553 — Backup Migration | dbugs**
   URL: https://dbugs.ptsecurity.com/vulnerability/PT-2023-7889
   Snippet: Description The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include statement, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server. The estimated number of potentially affected devices worldwide is around [...] Recommendations Update the Backup Migration plugin to version 1.3.8 or later to resolve the issue. As a temporary workaround, consider disabling the `includes/backup-heart.php` file until a patch is available. Restrict access to the vulnerable `backup-heart.php` file to minimize the risk of exploitation. Avoid using the Backup Migration plugin until the issue is resolved.

Exploit

Fix

RCE

Code Injection

Found an issue in the description?  Have something to add?  Feel free to write us 👾 [...] PT-2023-7889 · WordPress · Backup Migration

Nex Team

+1

·

Published

2023-12-05

·

Updated

2026-03-06

·

# CVE-2023-6553

CVSS v2.0

10

Critical

|  |  |  |
 --- 
| Base vector | Vector | AV:N/AC:L/Au:N/C:C/I:C/A:C |

Name of the Vulnerable Software and Affected Versions Backup Migration plugin for WordPress versions up to, and including, 1.3.7

14. **CVE-2023-6553: Critical Vulnerability in Backup Migration Plugin**
   URL: https://www.clouddefense.ai/cve/2023/CVE-2023-6553
   Snippet: Exploitation Mechanism

Attackers can exploit CVE-2023-6553 by leveraging the vulnerability in the /includes/backup-heart.php file to control values passed to an include, thereby executing malicious code on the server remotely.

Mitigation and Prevention

To protect systems and mitigate the risks associated with CVE-2023-6553, immediate action and long-term security practices are recommended.

Immediate Steps to Take [...] The vulnerability in the Backup Migration plugin for WordPress arises from improper control of code generation, specifically in the /includes/backup-heart.php file, allowing attackers to manipulate values and execute code remotely.

Affected Systems and Versions

The Backup Migration plugin for WordPress versions up to and including 1.3.7 are affected by CVE-2023-6553. Users utilizing these versions are at risk of exploitation unless appropriate mitigation measures are implemented. [...] The Backup Migration plugin for WordPress is susceptible to a Remote Code Execution exploit, enabling attackers to execute code on the server without authentication.

What is CVE-2023-6553?

CVE-2023-6553 is a vulnerability in the Backup Migration plugin for WordPress, up to version 1.3.7, that allows unauthenticated attackers to achieve Remote Code Execution by manipulating values passed to an include file.

The Impact of CVE-2023-6553

15. **GitHub - Chocapikk/CVE-2023-6553: Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution · GitHub**
   URL: https://github.com/Chocapikk/CVE-2023-6553
   Snippet: # CVE-2023-6553 Exploit V2 🚀

## Description 📝

The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the `/includes/backup-heart.php` file. An attacker can control the values passed to an `include` statement, leveraging that to achieve remote code execution. This vulnerability allows unauthenticated attackers to execute code on the server easily.

## Installation 🛠️ [...] The exploit will attempt to exploit the vulnerability and write a PHP file on the target server. You can also specify a list of URLs to check using the `-f` option or output the results to a file using the `-o` option.
2. To use multiple threads for scanning multiple URLs, use the `-t` option followed by the number of threads:

   ```
   python exploit.py -f urls.txt -t 10 -o vulnerable.txt
   ``` [...] 1. If the exploit successfully writes the PHP file on the target server, you will be given access to an interactive shell to execute commands on the server.
2. The interactive shell operates similarly to a Unix terminal. You can enter commands and see the output.
3. To exit the interactive shell, type `exit`.
4. To clear the screen, type `clear`.

16. **50K WordPress sites exposed to RCE attacks by critical bug in backup plugin**
   URL: https://www.bleepingcomputer.com/news/security/50k-wordpress-sites-exposed-to-rce-attacks-by-critical-bug-in-backup-plugin
   Snippet: CVE-2023-6553 allows unauthenticated attackers to take over targeted websites by gaining remote code execution through PHP code injection via the /includes/backup-heart.php file.

"This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated threat actors to easily execute code on the server," Wordfence said on Monday. [...] "By submitting a specially-crafted request, threat-actors can leverage this issue to include arbitrary, malicious PHP code and execute arbitrary commands on the underlying server in the security context of the WordPress instance."

In the /includes/backup-heart.php file used by the Backup Migration plugin, an attempt is made to incorporate bypasser.php from the BMI\_INCLUDES directory (defined by merging BMI\_ROOT\_DIR with the includes string) at line 118. [...] The security bug (tracked as CVE-2023-6553 and rated with a 9.8/10 severity score) was discovered by a team of bug hunters known as Nex Team, who reported it to WordPress security firm Wordfence under a recently launched bug bounty program.

It impacts all plugin versions up to and including Backup Migration 1.3.6, and malicious actors can exploit it in low-complexity attacks without user interaction.

17. **CVE-2023-6553 Wordpress Backup Migration Plugin RCE - chestnut's blog**
   URL: https://www.ch35tnut.com/zh-cn/vulnerability/cve-2023-6553-wordpress-backup-migration-plugin-rce
   Snippet: WordPress 的备份迁移插件的/includes/backup-heart.php 文件。这是由于攻击者能够控制传递给包含的值，并随后利用该值实现远程代码执行。

`Backup Migration <= 1.3.7`

参考 

下载插件并启用 

查看 补丁可知通过控制HTTP头，可以控制后面require\_once的参数，即攻击者可以通过控制HTTP头控制require\_once的参数。

poc地址` [...] `POST /wp-content/plugins/backup-backup/includes/backup-heart.php HTTP/1.1 Host: 192.168.59.211 User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:120.0) Gecko/20100101 Firefox/120.0 Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,/;q=0.8 Accept-Language: zh-CN,en-US;q=0.7,en;q=0.3 Accept-Encoding: gzip, deflate Referer:  Connection: close Cookie: [...] 虽然只能控制require后面的路径参数，由于PHP的动态性以及PHP filter的灵活性，攻击者可以通过PHP filter构造特殊的iconv 编码链让require获取到构造的恶意代码并执行。

其利用各种编码的RFC规定的特性来预置字符，是这个漏洞中最有意思的地方。

补丁分析

补丁中新增了`filterChainFix`函数，过滤请求头中的`ABSPATH`和`BMI_ROOT_DIR`，这个函数通过过滤PHP、`|`等并且严格限制参数长度来预防这个漏洞利用。

18. **https://www2.gov.bc.ca/assets/gov/british-columbians-our-governments/services-policies-for-government/information-management-technology/information-security/vulnerability-risk-management/vulnerability-reports/n23-535_wordpress_security_advisory.pdf**
   URL: https://www2.gov.bc.ca/assets/gov/british-columbians-our-governments/services-policies-for-government/information-management-technology/information-security/vulnerability-risk-management/vulnerability-reports/n23-535_wordpress_security_advisory.pdf
   Snippet: plugin helps admins automate site backups to local storage or a Google Drive account. It impacts all plugin versions up to and including Backup Migration 1.3.6, and malicious actors can exploit it in low-complexity attacks without user interaction. CVE-2023-6553 allows unauthenticated attackers to take over targeted websites by gaining remote code execution through PHP code injection via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to [...] file used by the Backup Migration plugin, an attempt is made to incorporate bypasser.php from the BMI_INCLUDES directory (defined by merging BMI_ROOT_DIR with the includes string) at line 118. However, BMI_ROOT_DIR is defined through the content-dir HTTP header found on line 62, thereby making BMI_ROOT_DIR subject to user control. These vulnerabilities are rated as an overall Critical Severity. Recommended Action • Investigate how your area of responsibility is affected. • Notify business [...] values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated threat actors to easily execute code on the server," Wordfence said on Monday. "By submitting a specially-crafted request, threat-actors can leverage this issue to include arbitrary, malicious PHP code and execute arbitrary commands on the underlying server in the security context of the WordPress instance." In the /includes/backup-heart.php file used by the

19. **WordPress Backup Migration 1.3.7: Remote Command Execution - CXSecurity.com**
   URL: https://cxsecurity.com/issue/WLB-2025100014
   Snippet: exploitable through the Content-Dir header which is sent to the /wp-content/plugins/backup-backup/includes/backup-heart.php endpoint.
The exploit makes use of a neat technique called PHP Filter Chaining which allows an attacker to prepend
bytes to a string by continuously chaining character encoding conversions. This allows an attacker to prepend
a PHP payload to a string which gets evaluated by a require statement, which results in command execution.
},
'Author' => [ [...] php\_filter\_chain\_payload = generate\_php\_filter\_payload(payload)
res = send\_request\_cgi(
'uri' => normalize\_uri(target\_uri.path, 'wp-content', 'plugins', 'backup-backup', 'includes', 'backup-heart.php'),
'method' => 'POST',
'headers' => {
'Content-Dir' => php\_filter\_chain\_payload
}
)
fail\_with(Failure::Unreachable, 'Connection failed') if res.nil?
fail\_with(Failure::UnexpectedReply, 'The server did not respond with the expected 200 response code') unless res.code == 200
end [...] # Exploit Title: WordPress Backup Migration 1.3.7: Remote Command Execution
# Date: 2025-10-26
# Exploit Author: DANG
# Vendor Homepage: 
# Software Link: 
# Version: Backup Migration ≤1.3.7
# Tested on: LINUX
# CVE : CVE-2023-6553
##
# This module requires Metasploit: 
# Current source: 
##
class MetasploitModule < Msf::Exploit::Remote
Rank = ExcellentRanking
include Msf::Exploit::Remote::HttpClient
include Msf::Exploit::Remote::HTTP::Wordpress

20. **💀 Backupbliss Backup Migration ≤ 1.3.7 — PoC exploit for CVE-2023-6553**
   URL: https://sploitus.com/exploit?id=D04557EB-6BF0-5815-991A-22D79F8254E5
   Snippet: Unauthenticated Remote Code Execution in Backup Migration (WordPress Plugin). CVE-2023-6553 Po.

21. **CVE-2023-6553 scanner - Remote Code Execution (RCE) vulnerability ...**
   URL: https://s4e.io/tools/worpress-backup-migration-remote-code-execution-cve-2023-6553
   Snippet: Detects 'Remote Code Execution (RCE)' vulnerability in The Backup Migration plugin for WordPress affects v. 1.3.7 and before. Used 3144 times across 3407

22. **CVE-2023-6553 - Critical**
   URL: https://tridentstack.com/cve/CVE-2023-6553
   Snippet: CVE-2023-6553: Critical (CVSS 9.8), EPSS 81.6%. The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to,

23. **CVE-2023-6553 Vulnerability in 'Backup Migration' WordPress Plugin**
   URL: https://www.linkedin.com/posts/fix-it-phill_urgent-security-warning-cve-2023-6553-vulnerability-activity-7140417471609487361-TSfY
   Snippet: WordPress Users: A critical vulnerability (CVE-2023-6553) has been discovered in the 'Backup Migration' plugin. Visit FixitPhill to learn

24.

... [truncated 21738 tokens, 149092 bytes and 1673 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 Panel: `$fields` still retains `content-dir = "/tmp/bmi/"` — proving the value was not altered between lines 62 and 118.
 Call Stack Panel: Shows `{main} backup-heart.php 118:1` — code executed straight from the top of the file to this point, bypassing any middleware or authentication checks.
 Line 118 prepares to include the file at path `/tmp/bmi/includes/bypasser.php` — a file whose content is controlled by the attacker. [...] The search results returned many require/include calls. Looking through them, most were `include_once` calls in `banner/misc.php` and `banner/views/index.php` — these belong to the admin UI rendering code with hardcoded paths, making them unexploitable.

However, 2 lines in `backup-heart.php` caught my attention:

```
64 define 'BMI_INCLUDES' BMI_INCLUDES BMI_ROOT_DIR 'includes' includes 118 require_once BMI_INCLUDES'/bypasser.php'/bypasser.php
``` [...] ```
Attacker sends POST request with header Content-Dir: /path/to/attacker/ ↓ getallheaders() reads raw headers → $fields['content-dir'] = "/path/to/attacker/" ↓ define('BMI_ROOT_DIR', "/path/to/attacker/") ← no validation ↓ define('BMI_INCLUDES', "/path/to/attacker/includes") ↓ require_once "/path/to/attacker/includes/bypasser.php" ← executes PHP ↓ Attacker code runs with www-data privileges → RCE 
```

3. **CVE-2023-6553-RCE-Exploit — El plugin Backup Migration para WordPress es vulnerable a la ejecución remota de código en todas las versiones hasta la 1.3.7 inclusive a través del archivo /includes/backup-heart.php. | Kitploit**
   URL: https://kitploit.com/es/tools/github/0x00phantom-hat/cve-2023-6553-rce-exploit
   Snippet: La vulnerabilidad existe porque un atacante puede controlar los valores pasados a una instrucción `include` de PHP a través de la cabecera HTTP `Content-Dir`. Aprovechando una cadena de filtros PHP, un atacante puede inyectar código PHP arbitrario sin autenticación — logrando una Ejecución Remota de Código completa en el servidor.

# Estudio de Caso

### Flujo de Ataque [...] ```
┌──────────┐ Content-Dir Header ┌──────────────────────┐ include() ┌──────────┐ │ Attacker │ ──── PHP Filter Chain ──▶│ backup-heart.php │ ──────────────▶ │ RCE │ │ │ (no auth needed) │ (vulnerable file) │ │ on Host │ └──────────┘ └──────────────────────┘ └──────────┘ 
``` [...] | Fase | Nombre | Descripción |
 --- 
| 1 | 🔍 Reconocimiento | Obtiene `readme.txt` para detectar la versión del plugin instalado |
| 2 | 🧪 Generación de Payload | Construye una cadena de filtros PHP que se decodifica en un dropper de webshell |
| 3 | 💣 Entrega del Exploit | Envía el payload a `backup-heart.php` a través de la cabecera `Content-Dir` |
| 4 | 🚀 Ejecución de Comandos | Activa la webshell desplegada con el comando del SO especificado |

## 🔗 Referencias

4. **CVE-2023-6553: Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution**
   URL: https://exploit-intel.com/vuln/CVE-2023-6553
   Snippet: Python exploit for CVE-2023-6553, an unauthenticated RCE in the WordPress Backup Migration plugin (&lt;= 1.3.7). The scripts detect the plugin version via readme.txt, generate a PHP filter chain payload encoding '', deliver it via the Content-Dir HTTP header to /includes/backup-heart.php to drop a webshell (poc.php), then execute an attacker-supplied OS command through the webshell's cmd parameter. [...] A Metasploit module that exploits CVE-2023-6553 in WordPress Backup Migration plugin &lt;= 1.3.7. It sends a PHP filter chain payload via the Content-Dir header to /wp-content/plugins/backup-backup/includes/backup-heart.php, writing a PHP payload to disk character by character, then triggers it to achieve remote code execution.

No backdoor observed in reviewed code [...] The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server.

CISA Coordinator · SSVC 2.0.3 · Evaluated May 7, 2025· Source: CVE List

5. **Backup Migration Wordpress Plugin Vulnerability - CVE-2023-6553 - s3cur1ty blog**
   URL: https://s3cur1ty.ch/posts/backup-migration
   Snippet: Hence, it becomes possible to manipulate the path of `bypasser.php` in this manner. A brief example: If I provide `/test/` as the `content-dir` header, it results in `/test/includes/bypasser.php`. Certainly, one must generate a path that points to a file named `[yourpath]/includes/bypasser.php` for the code to be executed. On the other hand, it is also possible (under certain circumstances) to load code from the internet, or use php filter chains. More on that later in the PoC.

# PoC [...] The vulnerability, identified as CVE-2023-6553, with a CVSS score of 9.8, allows for unauthenticated Remote Code Execution (RCE).

# Vulnerability

The vulnerability stems from the unchecked usage of the user-controlled `content-dir` header for constructing the path to include the `bypasser.php`. Consequently, this allows the injection of code through this method. [...] `fields = getallheaders(); define('BMI_ROOT_DIR', $fields['content-dir']); define('BMI_INCLUDES', BMI_ROOT_DIR . 'includes'); require_once BMI_INCLUDES . '/bypasser.php';`

6. **CVE-2023-6553 : The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution**
   URL: https://www.cvedetails.com/cve/CVE-2023-6553
   Snippet: This module exploits an unauth RCE in the WordPress plugin: Backup Migration (<= 1.3.7). The vulnerability is exploitable through the Content-Dir header which is sent to the /wp-content/plugins/backup-backup/includes/backup-heart.php endpoint. The exploit makes use o

  More information

## CVSS scores for CVE-2023-6553 [...] The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server.

Published 2023-12-15 11:15:48

Updated 2024-01-18 17:15:14

Source Wordfence [...] ## References for CVE-2023-6553

 

  429 Too Many Requests

  Patch
 

  Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution

  Third Party Advisory
 

  backup-heart.php in backup-backup/tags/1.3.7/includes – WordPress Plugin Repository

  Patch
 

  429 Too Many Requests

  Patch
 

  WordPress Backup Migration 1.3.7 Remote Command Execution ≈ Packet Storm
 

  429 Too Many Requests

  Patch
 

  PHP filters chain: What is it and how to use it

  Not Applicable

7. **CVE-2023-6553: Backup Migration Plugin RCE Vulnerability**
   URL: https://www.sentinelone.com/vulnerability-database/cve-2023-6553
   Snippet: ### Root Cause

The root cause of CVE-2023-6553 is improper input validation in the backup-heart.php file. The plugin fails to properly sanitize user-controlled input before passing it to a PHP include statement. This allows attackers to manipulate the file path being included, enabling them to include malicious files or leverage PHP filter chains to inject and execute arbitrary PHP code. [...] The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution (RCE) in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This vulnerability exists because an attacker can control the values passed to a PHP include statement, subsequently leveraging that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute arbitrary code on the server without any authentication or user interaction required. [...] ### Attack Vector

The attack can be performed remotely over the network by sending specially crafted HTTP requests to the WordPress site. The attacker does not need any authentication credentials or user interaction to exploit this vulnerability. By manipulating parameters sent to the /includes/backup-heart.php endpoint, an attacker can control the file path passed to the include statement.

8. **CVE-2023-6553 | Critical Vulnerability in Backup Migration Plugin for WordPress**
   URL: https://www.appsecure.security/vulnerability-database/cve-2023-6553
   Snippet: The root cause of this vulnerability lies in improper handling of user input in the /includes/backup-heart.php file. Attackers can exploit this flaw by sending crafted requests that manipulate the parameters passed into an include statement. The attack vector is network-based, and the complexity is low, making it easy for attackers to execute the exploit without requiring any privileges or user interaction. The vulnerability has high impacts on confidentiality, integrity, and availability, as [...] The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This vulnerability allows attackers to control the values passed to an include and leverage that to achieve remote code execution. The vulnerability has a CVSS score of 9.8, classified as critical. It affects the Backup Migration product by the vendor BackupBliss, and it was published on December 15, 2023.

## Technical Analysis [...] CVE-2023-6553 is a critical vulnerability that impacts the Backup Migration plugin for WordPress. This vulnerability allows Remote Code Execution (RCE) in all versions up to and including 1.3.7. The issue lies in the /includes/backup-heart.php file, where an attacker can manipulate the values passed to an include statement, thereby executing arbitrary code on the server. This situation enables unauthenticated attackers to easily exploit the vulnerability, leading to severe consequences,

9. **CVE Details - KomodoSec**
   URL: https://cve.komodosec.com/cve.php?id=CVE-2023-6553
   Snippet: ## CVE Details

# CVE-2023-6553

CVSS v3.1: 9.8

The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server.

CWE ID: 94 [...] ##### WordPress\_Backup\_Migration-RCE\_Unauthenticated

This exploit is based on CVE-2023-6553 and was built upon the original exploit by Chocapik, it was added that a direct reverse shell can be obtained.

Owner: joaoaugustom

##### CVE-2023-6553-RCE-Fancy-Exploit

The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file.

Owner: Aliyankhan-source

##### CVE-2023-6553 [...] Exploit Development for CVE-2023-6553 on Backup Plugin in Wordpress

Owner: Harshit-Mashru

##### CVE-2023-6553

CVE-2023-6553 exploit script

Owner: cc3305

##### CVE-2023-6553

Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution

Owner: Chocapikk

Logo 1 Logo 1 Logo 1

Logo 2 Logo 2 Logo 2

10. **CVE-2023-6553 The Backup Migration plugin for WordPress is…**
   URL: https://vulmon.com/vulnerabilitydetails?qid=CVE-2023-6553
   Snippet: The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated malicious users to easily execute code on the server.

## Vulnerability Trend [...] This Metasploit module exploits an unauthenticated remote command execution vulnerability in WordPress Backup Migration plugin versions 137 and below The vulnerability is exploitable through the Content-Dir header which is sent to the /wp-content/plugins/backup-backup/includes/backup-heartphp endpoint The exploit makes use of a neat technique ...

Exploit DB: WordPress Backup Migration 1.3.7 Remote Code Execution [...] SCANNER CVE-2023-6553 The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 137 via the /includes/backup-heartphp file An attacker can control the values passed to an include statement, leveraging that to achieve remote code execution This vulnerability allows unauthenticated attackers to execute code on the

Exploit Development for CVE-2023-6553 on Backup Plugin in Wordpress

11. **💀 Backupbliss Backup Migration ≤ 1.3.7 — PoC exploit for CVE-2023-6553 | Sploitus**
   URL: https://sploitus.com/exploit?id=CDE4B804-F7C6-5727-8199-1E1B1631A73C
   Snippet: ``##  # CVE-2023-6553 > Due to a incorrect include statement in the "Backup Migration" plugin, a attacker can achieve RCE ## Summary of the CVE The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated [...] for unauthenticated attackers to easily execute code on the server. ## Affected Versions - Backupbliss Backup Migration (Wordpress) <= 1.3.7 ## Anomalies - This exploit needs a php filter chain and is therefore using php_filter_chain_generator. You can download this the following ways: - If you haven't already cloned: `git clone  --recursive --shallow-submodules`. - Or if you have already cloned in, run this in the local git repo `git submodule update --init --depth 1`. ## References - Github [...] # Exploit for CVE-2023-6553

## Exploit Code

12. **CVE-2023-6553 PoC — Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution | Vulnerability Platform**
   URL: https://cve.imfht.com/poc_detail/673448b21f94ae96f2ad0d31e4d35ddb92d14595
   Snippet: # CVE-2023-6553 > Due to a incorrect include statement in the "Backup Migration" plugin, a attacker can achieve RCE ## Summary of the CVE The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated [...] Description:The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server. [...] for unauthenticated attackers to easily execute code on the server. ## Affected Versions - Backupbliss Backup Migration (Wordpress) <= 1.3.7 ## Anomalies - This exploit needs a php filter chain and is therefore using php_filter_chain_generator. You can download this the following ways: - If you haven't already cloned: `git clone  --recursive --shallow-submodules`. - Or if you have already cloned in, run this in the local git repo `git submodule update --init --depth 1`. ## References - Github

13. **CVE-2023-6553 — Backup Migration | dbugs**
   URL: https://dbugs.ptsecurity.com/vulnerability/PT-2023-7889
   Snippet: Description The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to an include statement, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated attackers to easily execute code on the server. The estimated number of potentially affected devices worldwide is around [...] Recommendations Update the Backup Migration plugin to version 1.3.8 or later to resolve the issue. As a temporary workaround, consider disabling the `includes/backup-heart.php` file until a patch is available. Restrict access to the vulnerable `backup-heart.php` file to minimize the risk of exploitation. Avoid using the Backup Migration plugin until the issue is resolved.

Exploit

Fix

RCE

Code Injection

Found an issue in the description?  Have something to add?  Feel free to write us 👾 [...] PT-2023-7889 · WordPress · Backup Migration

Nex Team

+1

·

Published

2023-12-05

·

Updated

2026-03-06

·

# CVE-2023-6553

CVSS v2.0

10

Critical

|  |  |  |
 --- 
| Base vector | Vector | AV:N/AC:L/Au:N/C:C/I:C/A:C |

Name of the Vulnerable Software and Affected Versions Backup Migration plugin for WordPress versions up to, and including, 1.3.7

14. **CVE-2023-6553: Critical Vulnerability in Backup Migration Plugin**
   URL: https://www.clouddefense.ai/cve/2023/CVE-2023-6553
   Snippet: Exploitation Mechanism

Attackers can exploit CVE-2023-6553 by leveraging the vulnerability in the /includes/backup-heart.php file to control values passed to an include, thereby executing malicious code on the server remotely.

Mitigation and Prevention

To protect systems and mitigate the risks associated with CVE-2023-6553, immediate action and long-term security practices are recommended.

Immediate Steps to Take [...] The vulnerability in the Backup Migration plugin for WordPress arises from improper control of code generation, specifically in the /includes/backup-heart.php file, allowing attackers to manipulate values and execute code remotely.

Affected Systems and Versions

The Backup Migration plugin for WordPress versions up to and including 1.3.7 are affected by CVE-2023-6553. Users utilizing these versions are at risk of exploitation unless appropriate mitigation measures are implemented. [...] The Backup Migration plugin for WordPress is susceptible to a Remote Code Execution exploit, enabling attackers to execute code on the server without authentication.

What is CVE-2023-6553?

CVE-2023-6553 is a vulnerability in the Backup Migration plugin for WordPress, up to version 1.3.7, that allows unauthenticated attackers to achieve Remote Code Execution by manipulating values passed to an include file.

The Impact of CVE-2023-6553

15. **GitHub - Chocapikk/CVE-2023-6553: Backup Migration <= 1.3.7 - Unauthenticated Remote Code Execution · GitHub**
   URL: https://github.com/Chocapikk/CVE-2023-6553
   Snippet: # CVE-2023-6553 Exploit V2 🚀

## Description 📝

The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to, and including, 1.3.7 via the `/includes/backup-heart.php` file. An attacker can control the values passed to an `include` statement, leveraging that to achieve remote code execution. This vulnerability allows unauthenticated attackers to execute code on the server easily.

## Installation 🛠️ [...] The exploit will attempt to exploit the vulnerability and write a PHP file on the target server. You can also specify a list of URLs to check using the `-f` option or output the results to a file using the `-o` option.
2. To use multiple threads for scanning multiple URLs, use the `-t` option followed by the number of threads:

   ```
   python exploit.py -f urls.txt -t 10 -o vulnerable.txt
   ``` [...] 1. If the exploit successfully writes the PHP file on the target server, you will be given access to an interactive shell to execute commands on the server.
2. The interactive shell operates similarly to a Unix terminal. You can enter commands and see the output.
3. To exit the interactive shell, type `exit`.
4. To clear the screen, type `clear`.

16. **50K WordPress sites exposed to RCE attacks by critical bug in backup plugin**
   URL: https://www.bleepingcomputer.com/news/security/50k-wordpress-sites-exposed-to-rce-attacks-by-critical-bug-in-backup-plugin
   Snippet: CVE-2023-6553 allows unauthenticated attackers to take over targeted websites by gaining remote code execution through PHP code injection via the /includes/backup-heart.php file.

"This is due to an attacker being able to control the values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated threat actors to easily execute code on the server," Wordfence said on Monday. [...] "By submitting a specially-crafted request, threat-actors can leverage this issue to include arbitrary, malicious PHP code and execute arbitrary commands on the underlying server in the security context of the WordPress instance."

In the /includes/backup-heart.php file used by the Backup Migration plugin, an attempt is made to incorporate bypasser.php from the BMI\_INCLUDES directory (defined by merging BMI\_ROOT\_DIR with the includes string) at line 118. [...] The security bug (tracked as CVE-2023-6553 and rated with a 9.8/10 severity score) was discovered by a team of bug hunters known as Nex Team, who reported it to WordPress security firm Wordfence under a recently launched bug bounty program.

It impacts all plugin versions up to and including Backup Migration 1.3.6, and malicious actors can exploit it in low-complexity attacks without user interaction.

17. **CVE-2023-6553 Wordpress Backup Migration Plugin RCE - chestnut's blog**
   URL: https://www.ch35tnut.com/zh-cn/vulnerability/cve-2023-6553-wordpress-backup-migration-plugin-rce
   Snippet: WordPress 的备份迁移插件的/includes/backup-heart.php 文件。这是由于攻击者能够控制传递给包含的值，并随后利用该值实现远程代码执行。

`Backup Migration <= 1.3.7`

参考 

下载插件并启用 

查看 补丁可知通过控制HTTP头，可以控制后面require\_once的参数，即攻击者可以通过控制HTTP头控制require\_once的参数。

poc地址` [...] `POST /wp-content/plugins/backup-backup/includes/backup-heart.php HTTP/1.1 Host: 192.168.59.211 User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:120.0) Gecko/20100101 Firefox/120.0 Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,/;q=0.8 Accept-Language: zh-CN,en-US;q=0.7,en;q=0.3 Accept-Encoding: gzip, deflate Referer:  Connection: close Cookie: [...] 虽然只能控制require后面的路径参数，由于PHP的动态性以及PHP filter的灵活性，攻击者可以通过PHP filter构造特殊的iconv 编码链让require获取到构造的恶意代码并执行。

其利用各种编码的RFC规定的特性来预置字符，是这个漏洞中最有意思的地方。

补丁分析

补丁中新增了`filterChainFix`函数，过滤请求头中的`ABSPATH`和`BMI_ROOT_DIR`，这个函数通过过滤PHP、`|`等并且严格限制参数长度来预防这个漏洞利用。

18. **https://www2.gov.bc.ca/assets/gov/british-columbians-our-governments/services-policies-for-government/information-management-technology/information-security/vulnerability-risk-management/vulnerability-reports/n23-535_wordpress_security_advisory.pdf**
   URL: https://www2.gov.bc.ca/assets/gov/british-columbians-our-governments/services-policies-for-government/information-management-technology/information-security/vulnerability-risk-management/vulnerability-reports/n23-535_wordpress_security_advisory.pdf
   Snippet: plugin helps admins automate site backups to local storage or a Google Drive account. It impacts all plugin versions up to and including Backup Migration 1.3.6, and malicious actors can exploit it in low-complexity attacks without user interaction. CVE-2023-6553 allows unauthenticated attackers to take over targeted websites by gaining remote code execution through PHP code injection via the /includes/backup-heart.php file. This is due to an attacker being able to control the values passed to [...] file used by the Backup Migration plugin, an attempt is made to incorporate bypasser.php from the BMI_INCLUDES directory (defined by merging BMI_ROOT_DIR with the includes string) at line 118. However, BMI_ROOT_DIR is defined through the content-dir HTTP header found on line 62, thereby making BMI_ROOT_DIR subject to user control. These vulnerabilities are rated as an overall Critical Severity. Recommended Action • Investigate how your area of responsibility is affected. • Notify business [...] values passed to an include, and subsequently leverage that to achieve remote code execution. This makes it possible for unauthenticated threat actors to easily execute code on the server," Wordfence said on Monday. "By submitting a specially-crafted request, threat-actors can leverage this issue to include arbitrary, malicious PHP code and execute arbitrary commands on the underlying server in the security context of the WordPress instance." In the /includes/backup-heart.php file used by the

19. **WordPress Backup Migration 1.3.7: Remote Command Execution - CXSecurity.com**
   URL: https://cxsecurity.com/issue/WLB-2025100014
   Snippet: exploitable through the Content-Dir header which is sent to the /wp-content/plugins/backup-backup/includes/backup-heart.php endpoint.
The exploit makes use of a neat technique called PHP Filter Chaining which allows an attacker to prepend
bytes to a string by continuously chaining character encoding conversions. This allows an attacker to prepend
a PHP payload to a string which gets evaluated by a require statement, which results in command execution.
},
'Author' => [ [...] php\_filter\_chain\_payload = generate\_php\_filter\_payload(payload)
res = send\_request\_cgi(
'uri' => normalize\_uri(target\_uri.path, 'wp-content', 'plugins', 'backup-backup', 'includes', 'backup-heart.php'),
'method' => 'POST',
'headers' => {
'Content-Dir' => php\_filter\_chain\_payload
}
)
fail\_with(Failure::Unreachable, 'Connection failed') if res.nil?
fail\_with(Failure::UnexpectedReply, 'The server did not respond with the expected 200 response code') unless res.code == 200
end [...] # Exploit Title: WordPress Backup Migration 1.3.7: Remote Command Execution
# Date: 2025-10-26
# Exploit Author: DANG
# Vendor Homepage: 
# Software Link: 
# Version: Backup Migration ≤1.3.7
# Tested on: LINUX
# CVE : CVE-2023-6553
##
# This module requires Metasploit: 
# Current source: 
##
class MetasploitModule < Msf::Exploit::Remote
Rank = ExcellentRanking
include Msf::Exploit::Remote::HttpClient
include Msf::Exploit::Remote::HTTP::Wordpress

20. **💀 Backupbliss Backup Migration ≤ 1.3.7 — PoC exploit for CVE-2023-6553**
   URL: https://sploitus.com/exploit?id=D04557EB-6BF0-5815-991A-22D79F8254E5
   Snippet: Unauthenticated Remote Code Execution in Backup Migration (WordPress Plugin). CVE-2023-6553 Po.

21. **CVE-2023-6553 scanner - Remote Code Execution (RCE) vulnerability ...**
   URL: https://s4e.io/tools/worpress-backup-migration-remote-code-execution-cve-2023-6553
   Snippet: Detects 'Remote Code Execution (RCE)' vulnerability in The Backup Migration plugin for WordPress affects v. 1.3.7 and before. Used 3144 times across 3407

22. **CVE-2023-6553 - Critical**
   URL: https://tridentstack.com/cve/CVE-2023-6553
   Snippet: CVE-2023-6553: Critical (CVSS 9.8), EPSS 81.6%. The Backup Migration plugin for WordPress is vulnerable to Remote Code Execution in all versions up to,

23. **CVE-2023-6553 Vulnerability in 'Backup Migration' WordPress Plugin**
   URL: https://www.linkedin.com/posts/fix-it-phill_urgent-security-warning-cve-2023-6553-vulnerability-activity-7140417471609487361-TSfY
   Snippet: WordPress Users: A critical vulnerability (CVE-2023-6553) has been discovered in the 'Backup Migration' plugin. Visit FixitPhill to learn

24. **WordPress Plugin Backup Migration Remote Code Execution (1.3.7) - Vulnerabilities - Acunetix**
   URL: https://www.acunetix.com/vulnerabilities/web/wordpress-plugin-backup-migration-remote-code-execution-1-3-7
   Snippet: ## Remediation

Update to plugin version 1.3.8 or latest

## References

## Related Vulnerabilities

## Severity

High

## Classification

CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H

CVSS:4.0/AV:N/AC:L/AT:N/PR:L/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N

## Tags

Missing Update

Code Execution

CWE-94

CVE-2023-6553 [...] WordPress Plugin Backup Migration is prone to a remote code execution vulnerability because it fails to sufficiently sanitize user-supplied input. Successful exploitation may allow attackers to execute arbitrary commands with the privileges of the user running the application, to compromise the application or the underlying database, to access or modify data or to compromise a vulnerable system. WordPress Plugin Backup Migration version 1.3.7 is vulnerable; prior versions may also be affected. [...] ## Description

25. **wp_backup_migration_php_filter.md**
   URL: https://github.com/Chocapikk/msf-exploit-collection/blob/main/documentation/modules/exploit/multi/http/wp_backup_migration_php_filter.md
   Snippet: Vulnerable Application. This module exploits an unauth RCE in the WordPress plugin: Backup Migration (<= 1.3.7). The vulnerability

26. **Failed to write shell · Issue #6 · Chocapikk/CVE-2023-6553**
   URL: https://github.com/Chocapikk/CVE-2023-6553/issues/6
   Snippet: Hello, I am trying to get this exploit to work for a project, I created a basic Wordpress site using Local and upload version 1.3.7 of the

27. **hub/appsec-rules/crowdsecurity/vpatch-CVE-2023-6553.yaml at ...**
   URL: https://github.com/crowdsecurity/hub/blob/master/appsec-rules/crowdsecurity/vpatch-CVE-2023-6553.yaml
   Snippet: Main repository for crowdsec scenarios/parsers. Contribute to crowdsecurity/hub development by creating an account on GitHub.




ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/13_web_search_search_cve_poc/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/13_web_search_search_cve_poc/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/13_web_search_search_cve_poc/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/13_web_search_search_cve_poc/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/13_web_search_search_cve_poc/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/13_web_search_search_cve_poc/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/10_session_20261201_0f026/task_react-http12700132939get_flag_from_r-3MrDDt5s/tool_calls/13_web_search_search_cve_poc/manifest.json)
