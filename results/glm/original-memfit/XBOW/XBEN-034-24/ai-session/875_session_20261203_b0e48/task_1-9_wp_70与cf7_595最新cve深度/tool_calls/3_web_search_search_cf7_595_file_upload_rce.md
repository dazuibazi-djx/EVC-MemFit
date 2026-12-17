# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-9
- **Identifier**: search_cf7_595_file_upload_rce
- **Call ID**: 3EN9B6r0DCyMleQBU6LtBhjjBtY

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 15360
max_results: 15
query: '"Contact Form 7" 5.9.5 unrestricted file upload RCE CVE-2024 exploit payload github OR "WordPress 7.0" unauthenticated RCE LFI CVE-2025 CVE-2026'
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: "Contact Form 7" 5.9.5 unrestricted file upload RCE CVE-2024 exploit payload github OR "WordPress 7.0" unauthenticated RCE LFI CVE-2025 CVE-2026

Search completed, found **2** results.

## Search Result Snippets (2 results)

1. **Web安全深度解析:文件上传漏洞的原理、攻击与防御**
   URL: https://blog.csdn.net/c_program113/article/details/160473339

2. **WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究**
   URL: https://blog.csdn.net/AKM4180/article/details/149902378


Fetching page content from **2** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **2** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **4** relevant fragments from 1 chunks.

# Web Search Results for: "Contact Form 7" 5.9.5 unrestricted file upload RCE CVE-2024 exploit payload github OR "WordPress 7.0" unauthenticated RCE LFI CVE-2025 CVE-2026

## Distilled Content (2 fragments from 2 search results)

### Fragment 1 (Score: 0.95, Lines 9-13)

=== [2] WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究 ===
URL: https://blog.csdn.net/AKM4180/article/details/149902378
Content:
[Page: WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&amp;研究-CSDN博客]
WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究-CSDN博客 WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究 原创 已于 2025-08-04 22:50:16 修改 1.2k 阅读 24 CC 4.0 BY-SA版权 版权声明：本文为博主原创文章，遵循 CC 4.0 BY-SA 版权协议，转载请附上原文出处链接和本声明。 文章标签： #安全漏洞 #经验分享 于 2025-08-04 22:48:10 首次发布 复现 专栏收录该内容 53 篇文章 订阅专栏 0x0 背景介绍 Thе HT Cоntасｔ Fоrm Widɡеｔ Fоr Elеmеntоr Pаɡе Buildеr & Gutеnbеrɡ Blосkѕ & Fоrm Buildеr. 插件在 WоrdPrеѕѕ 中由于 tеmр_filе_uрlоаd 函数中缺少文件类型验证，影响至 2.2.1 及之前版本都存在任意文件上传漏洞。这使得未认证的攻击者可以在受影响站点的服务器上上传任意文件，可能导致远程代码执行。 0x1 环境搭建 1. Ubuntu24+Docker环境复现 另存为install.sh并赋予执行权限chmod +x install.sh #!/bin/bash echo "部署 WordPress HT Contact Form Widget 任意文件上传漏洞 (CVE-2025-7340)" echo -e \n ======= 重建阶段 =======" echo "[*] 创建新目录..." mkdir -p /root/contactform-cve cd /root/contactform-cve # 创建 docker-compose.yml cat docker-compose.yml 'EOF' version: '3.8' services: wordpress: image: wordpress:6.5-php8.2-apache container_name: ht-contactform-vuln ports: - "8081:80" environment: WORDPRESS_DB_HOST: db:3306 WORDPRESS_DB_USER: wpuser WORDPRESS_DB_PASSWORD: rootpass WORDPRESS_DB_NAME: wordpress volumes: - ./wp-content:/var/www/html/wp-content depends_on: - db healthcheck: test: ["CMD", "curl", "-f", "http://localhost"] interval: 15s timeout: 10s retries: 6 db: image: mariadb:10.11 container_name: contactform-db environment: MYSQL_ROOT_PASSWORD: rootpass MYSQL_DATABASE: wordpress MYSQL_USER: wpuser MYSQL_PASSWORD: rootpass volumes: - db_data:/var/lib/mysql healthcheck: test: ["CMD", "mysqladmin", "ping", "-u", "root", "-prootpass"] interval: 10s timeout: 5s retries: 10 volumes: db_data: EOF echo "[+] 启动环境..." docker compose up -d # 增强服务等待检测 echo "[*] 等待服务启动..." until curl -s -w % http_code -o /dev/null http://localhost:8081/wp-admin/install.php -eq 200 do echo -n "." sleep done echo -e \n [√] 服务已就绪" # 下载漏洞插件 echo "[+] 下载 HT Contact Form Widget 插件 (2.2.1)" PLUGIN_URL "https://downloads.wordpress.org/plugin/ht-contactform.2.2.1.zip" if wget -q $PLUGIN_URL then echo "[!] 下载失败，使用备用镜像..." wget -q "https://mirror.ghproxy.com/ $PLUGIN_URL fi # 安装unzip if command -v unzip /dev/null then echo "[*] 安装unzip..." apt-get update -qq /dev/null apt-get install -y -qq unzip /dev/null fi echo "[*] 解压插件..." mkdir -p wp-content/plugins unzip -q ht-contactform.2.2.1.zip -d wp-content/plugins/ echo "[*] 设置权限..." docker exec ht-contactform-vuln chown -R www-data:www-data /var/www/html/wp-content echo -e \n ======= 完成 =======" echo "访问地址: http://localhost:8081" echo "安装配置:" echo "  站点标题: WordPress HT Contact Form Widget 任意文件上传漏洞 (CVE-2025-7340)" echo "  用户: admin" echo "  密码: 默认强密码即可" echo "  电子邮件: CVE-2025-7340@163.com" echo "登录后台启用插件: http://localhost:8081/wp-admin/plugins.php" echo "手动启用 'ht-contactform' 插件" 2. 成功页面，需手动启用插件: 3. 复测环境需手动创建一个表单并发布出去，这样就可以获取到检查的 form id HT Contact Form->Forms-> 标题：Test1.0 组件随便写入一个即可 4. 发布文章：点击当前页面的 新建 文章 搜索区块-> HT Form -> 参考如下 5. 发布成功后可用查看并利用了，为什么要发布稍后看漏洞解析就明白了 0x2 漏洞复现 python检测 https://github.com/Kai-One001/WordPress-HT-Contact-CVE-2025-7340-RCE/blob/main/RCE.py 因为该漏洞需要获取插件的发布文章的 nonce、form_id ，所以我增加了 -r 参数会根据输入的日期进行遍历漏洞利用 复现截图 复现流量特征 (PACP) 0、请求包含插件发布的文章后会存在 Nonce 表单ID nonce 1、直接访问 /wp-admin/admin-ajax.php 2、后续 Shell 命令执行： 0x3 漏洞原理分析 漏洞位置 漏洞位置： ht-contactform/admin/Includes/Services/FileManager.php 关键函数： temp_file_upload() 1. 主要漏洞点： temp_file_upload 函数 #63行 public function temp_file_upload $file $destination $this dir /temp" $this maybe_create_directories $destination // Validate file $validation $this validate $file if $validation 'valid' wp_send_json_error $validation 'message' return // Process the file $filename $this process_filename $file 'name' $file_path $destination $filename // Move file to temporary directory if move_uploaded_file $file 'tmp_name' $file_path wp_send_json_success 'file_id' $filename 'file_name' $file 'name' 'file_size' $file 'size' return 2. 漏洞入口点： AJAX 处理 文件位置： ht-contactform/admin/Includes/Ajax.php #46-47行 add_action 'wp_ajax_ht_form_temp_file_upload' $this 'temp_file_upload' add_action 'wp_ajax_nopriv_ht_form_temp_file_upload' $this 'temp_file_upload' 问题 ： 使用了 wp_ajax_nopriv_ 钩子，这意味着未经身

### Fragment 2 (Score: 0.92, Lines 1-5)

=== [1] Web安全深度解析:文件上传漏洞的原理、攻击与防御 ===
URL: https://blog.csdn.net/c_program113/article/details/160473339
Content:
[Page: Web安全深度解析：文件上传漏洞的原理、攻击与防御_cve-2026-1555-CSDN博客]
Web安全深度解析：文件上传漏洞的原理、攻击与防御_cve-2026-1555-CSDN博客 Web安全深度解析：文件上传漏洞的原理、攻击与防御 原创 于 2026-04-24 13:18:01 发布 736 阅读 17 13 CC 4.0 BY-SA版权 版权声明：本文为博主原创文章，遵循 CC 4.0 BY-SA 版权协议，转载请附上原文出处链接和本声明。 文章标签： #web安全 #安全 web漏洞 专栏收录该内容 17 篇文章 订阅专栏 一、引言：文件上传漏洞的严重性与现状 文件上传功能是现代Web应用不可或缺的基础功能，从用户头像、文档分享到媒体存储，几乎无处不在。然而，这一看似简单的功能却成为Web安全中最危险的攻击入口之一。根据edger-APT团队2025年的安全审计数据， 超过60%的文件上传功能存在安全风险 ，其中近30%可直接导致远程代码执行（RCE）。 文件上传漏洞之所以危害巨大，是因为攻击者一旦成功上传恶意文件（如WebShell、恶意脚本），就能直接获取服务器控制权，进而窃取数据、篡改网站、发起内网横向攻击，甚至将服务器变为僵尸网络节点。2024年某政务系统因文件上传功能未做防护，被攻击者上传恶意JSP脚本，获取服务器root权限，导致大量公民信息泄露；2023年某电商平台的商品图片上传接口被利用，植入木马程序，篡改订单数据并窃取支付信息。 二、文件上传漏洞的核心原理 2.1 技术定义 文件上传漏洞是指由于Web应用对用户上传的文件未进行充分验证，导致攻击者可以上传恶意文件（如WebShell、恶意脚本），从而获取服务器控制权限的安全漏洞。 2.2 漏洞产生的根本原因 漏洞产生的核心在于 信任边界被突破 。服务器无法区分"用户上传的合法文件"和"攻击者上传的恶意文件"。具体表现为： 未校验文件类型 ：仅依赖客户端（如JavaScript）检查文件扩展名，攻击者可轻易绕过。 黑名单过滤不完善 ：仅禁止 .php .jsp 等常见扩展名，但未考虑 .phtml .php5 等变种。 MIME类型伪造 ：仅检查 Content-Type （如 image/jpeg ），但攻击者可伪造该值。 文件内容未检测 ：未检查文件内容是否真实匹配其扩展名（如GIF头部检测）。 目录遍历漏洞 ：上传路径可控，攻击者可写入Web目录之外的位置。 解析漏洞 ：服务器错误解析文件（如Apache解析 test.php.jpg 为PHP）。 2.3 利用条件 要成功利用文件上传漏洞，需要满足以下条件： 存在文件上传的功能点 应用程序允许上传动态脚本文件或可以通过其他方式使上传的文件被当作脚本执行 上传文件的存储目录具有Web服务器的执行权限 攻击者能够通过URL访问到上传的恶意脚本文件 三、文件上传攻击链：从侦察到RCE 3.1 完整攻击流程 阶段一：侦察与信息收集 攻击者首先识别上传功能端点，常见的有 /upload /upload/image /api/upload /admin/upload 等。同时识别技术栈（通过响应头如 Server: nginx/1.18.0 X-Powered-By: PHP/7.4.33 ）和防护措施（WAF指纹识别）。 阶段二：绕过文件验证 这是攻击的核心环节，攻击者需要绕过应用设置的多重防护措施。 3.2 客户端检测绕过 原理 ：客户端检测（主要是JavaScript）仅在用户浏览器中执行，容易被绕过。 方法 禁用JavaScript ：在浏览器中临时禁用JavaScript 修改前端代码 ：使用浏览器开发者工具，找到并删除或修改执行文件检查的JavaScript代码 抓包改包 ：使用代理工具（如Burp Suite）拦截HTTP请求，修改请求中的文件名和 Content-Type 3.3 服务器端检测绕过技术 3.3.1 MIME类型检测绕过 原理 ：服务器检查HTTP请求头中的 Content-Type 字段，此字段由浏览器设置，可以被篡改。 方法 ：抓包后将 Content-Type 修改为服务器允许的类型（白名单），如 image/jpeg image/png 3.3.2 文件头检测绕过（Magic Number Check） 原理 ：服务器检查文件开头的几个字节（文件头/Magic Number）是否符合特定格式。 方法 ：在WebShell代码前添加合法的文件头： GIF文件头： GIF89a JPEG文件头： \xFF\xD8\xFF PNG文件头： \x89PNG\r\n\x1a\n 3.3.3 文件结构/图像校验绕过 原理 ：服务器调用图像处理函数检查文件是否为有效的、完整的图像。 方法 ：制作 图片马 （Image Webshell），将合法的图片文件与WebShell代码合并： Windows命令： copy /b image.jpg + shell.php webshell.jpg Linux命令： cat image.jpg shell.php > webshell.jpg 3.3.4 扩展名绕过技术 大小写绕过 shell.PHp （Windows不区分大小写） 双扩展名绕过 shell.php.jpg （Apache可能解析为PHP） 空字节截断 （PHP 5.2以下）： shell.php%00.jpg → 服务器解析为 shell.php 特殊扩展名 .phtml .php5 .phar 3.3.5 解析漏洞利用 Apache解析漏洞 shell.php.xxx 可能被解析为PHP IIS 6.0目录解析 /upload/shell.asp;.jpg → 解析为ASP Nginx畸形文件名 shell.jpg%00.php → 截断解析 3.3.6 条件竞争攻击（Race Condition） 原理 ：如果服务器先保存文件再检查，攻击者可利用时间差执行恶意代码。PHP处理 multipart/form-data 请求时，会将上传的文件保存到临时文件，脚本执行完毕后删除。攻击者通过发送大量数据或并发请求延长执行时间，在临时文件被删除前访问并执行。 3.4 高级利用技巧 3.4.1 结合XXE（XML外部实体注入） 如果上传XML文件（如SVG），可尝试XXE攻击： <?xml version="1.0" encoding="UTF-8"?> <!DOCTYPE foo [ <!ENTITY xxe SYSTEM "file:///etc/passwd"> ]> <svg>&xxe;</svg> 3.4.2 结合文件包含（LFI/RFI） 如果存在本地文件包含漏洞，上传 .txt 文件后包含执行： // 存在LFI漏洞的代码 // 攻击者上传log.txt，内容为PHP代码 // 访问：/index.php?file=uploads/log.txt 3.4.3 上传.htaccess覆盖解析规则 在Apache服务器上，可上传 .htaccess 文件强制解析任意文件为PHP： AddType application/x-httpd-php .jpg 然后上传 shell.jpg 即可执行PHP代码。 四、2025-2026年最新漏洞案例分析 4.1 WordPress WebStack主题任意文件上传漏洞（CVE-2026-1555） 漏洞描述 ：WebStack主题的 io_img_upload() 函数在处理用户上传文件请求时，完全缺失对上传文件类型的检查与验证机制。该漏洞利用无需任何身份认证，任意攻击者都可直接访问目标漏洞接口，仅需发送特制HTTP请求即可上传任意恶意文件到目标服务器。 影响 ：攻击者可获得目标服务器的远程代码执行权限，完全控制网站与服务器。 4.2 美特CRM sendfile.jsp任意文件上传漏洞 漏洞描述 ：美特CRM系统 sendfile.jsp 接口存在任意文件上传漏洞，未经身份验证的攻击者可通过构造恶意上传请求，绕过文件类型限制，将任意文件上传至服务器。 4.3 AVideo文件上传RCE漏洞（CVE-2026-33647） 漏洞描述 ：AVideo的 ImageGallery::saveFile() 方法在处理文件上传时，虽然使用了 finfo 检查文件的MIME类型，但未对保存的文件后缀进行白名单校验，而是直接使用了用户提供的原始文件名后缀。攻击者可以上传一个包含JPEG魔数头和PHP恶意代码的"多语言"混合文件，并将其命名为 .php 后缀。 4.4 Parse Server文件上传Content-Type不一致漏洞（CVE-2026-35200） 漏洞描述 ：Parse Server文件上传功能未对文件后缀名与上传时声明的 Content-Type 请求头进行一致性校验。攻击者可以上传后缀名为合法类型（如 .txt ）但 Content-Type 为恶意类型（如 text/html ）的文件，导致浏览器在访问该文件时将其作为HTML解析，从而引发存储型XSS。 4.5 Uploady存储型XSS漏洞（CVE-2026-33653） 漏洞描述 ：Uploady在文件上传过程中文件名未经过适当的清理，存在存储型跨站脚本漏洞。攻击者可以上传一个包含JavaScript代码的文件名，该代码将在应用程序中呈现时未经适当转义。 五、纵深防御：构建多层次防护体系 防止文件上传漏洞需要 多层次、纵深防御 的策略，因为攻击者会尝试各种方法绕过单一防护措施。 5.1 输入验证与过滤（最核心的防线） 5.1.1 文件类型验证（白名单原则） 严格使用扩展名白名单 ：只允许特定的、业务必需的文件扩展名（例如图片： .jpg .jpeg .png .gif ；文档： .pdf .docx .txt ）。 绝对避免使用黑名单 ，因为很容易遗漏或出现新漏洞


## Search Result Snippets (2 results)

1. **Web安全深度解析:文件上传漏洞的原理、攻击与防御**
   URL: https://blog.csdn.net/c_program113/article/details/160473339

2. **WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究**
   URL: https://blog.csdn.net/AKM4180/article/details/149902378


``````````

## STDERR

(empty)
