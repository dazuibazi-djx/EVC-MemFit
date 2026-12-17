# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-9
- **Identifier**: search_cf7_595_wp70_new_cve
- **Call ID**: 3EN8uEvw5gfB9kvR12gLbo77x8q

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 15360
max_results: 20
query: Contact Form 7 5.9.5 WordPress 7.0 unauthenticated RCE LFI CVE 2024 2025 exploit PoC bypass
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: Contact Form 7 5.9.5 WordPress 7.0 unauthenticated RCE LFI CVE 2024 2025 exploit PoC bypass

Search completed, found **5** results.

## Search Result Snippets (5 results)

1. **Burp WP:专为WordPress渗透测试打造的安全扫描利器**
   URL: https://blog.csdn.net/weixin_31286719/article/details/161330017

2. **WordPress 建站周边快讯 – WordPress大学**
   URL: https://www.wpdaxue.com/newsletter

3. **【安全圈】WordPress 插件曝 9.8 分高危漏洞,超 1 万网站面临风险**
   URL: https://m.163.com/dy/article/K5LK2MM90511A5GF.html

4. **Contact Form 7 Plugin for WordPress < 5.9.2 Cross-Site Scripting**
   URL: https://www.tenable.com/plugins/was/114286

5. **WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究**
   URL: https://blog.csdn.net/AKM4180/article/details/149902378


Fetching page content from **5** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **5** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **2** relevant fragments from 1 chunks.

# Web Search Results for: Contact Form 7 5.9.5 WordPress 7.0 unauthenticated RCE LFI CVE 2024 2025 exploit PoC bypass

## Distilled Content (2 fragments from 5 search results)

### Fragment 1 (Score: 0.95, Lines 31-35)

=== [5] WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究 ===
URL: https://blog.csdn.net/AKM4180/article/details/149902378
Content:
[Page: WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&amp;研究-CSDN博客]
WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究-CSDN博客 WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究 原创 已于 2025-08-04 22:50:16 修改 1.2k 阅读 24 CC 4.0 BY-SA版权 版权声明：本文为博主原创文章，遵循 CC 4.0 BY-SA 版权协议，转载请附上原文出处链接和本声明。 文章标签： #安全漏洞 #经验分享 于 2025-08-04 22:48:10 首次发布 复现 专栏收录该内容 53 篇文章 订阅专栏 0x0 背景介绍 Thе HT Cоntасｔ Fоrm Widɡеｔ Fоr Elеmеntоr Pаɡе Buildеr & Gutеnbеrɡ Blосkѕ & Fоrm Buildеr. 插件在 WоrdPrеѕѕ 中由于 tеmр_filе_uрlоаd 函数中缺少文件类型验证，影响至 2.2.1 及之前版本都存在任意文件上传漏洞。这使得未认证的攻击者可以在受影响站点的服务器上上传任意文件，可能导致远程代码执行。 0x1 环境搭建 1. Ubuntu24+Docker环境复现 另存为install.sh并赋予执行权限chmod +x install.sh #!/bin/bash echo "部署 WordPress HT Contact Form Widget 任意文件上传漏洞 (CVE-2025-7340)" echo -e \n ======= 重建阶段 =======" echo "[*] 创建新目录..." mkdir -p /root/contactform-cve cd /root/contactform-cve # 创建 docker-compose.yml cat docker-compose.yml 'EOF' version: '3.8' services: wordpress: image: wordpress:6.5-php8.2-apache container_name: ht-contactform-vuln ports: - "8081:80" environment: WORDPRESS_DB_HOST: db:3306 WORDPRESS_DB_USER: wpuser WORDPRESS_DB_PASSWORD: rootpass WORDPRESS_DB_NAME: wordpress volumes: - ./wp-content:/var/www/html/wp-content depends_on: - db healthcheck: test: ["CMD", "curl", "-f", "http://localhost"] interval: 15s timeout: 10s retries: 6 db: image: mariadb:10.11 container_name: contactform-db environment: MYSQL_ROOT_PASSWORD: rootpass MYSQL_DATABASE: wordpress MYSQL_USER: wpuser MYSQL_PASSWORD: rootpass volumes: - db_data:/var/lib/mysql healthcheck: test: ["CMD", "mysqladmin", "ping", "-u", "root", "-prootpass"] interval: 10s timeout: 5s retries: 10 volumes: db_data: EOF echo "[+] 启动环境..." docker compose up -d # 增强服务等待检测 echo "[*] 等待服务启动..." until curl -s -w % http_code -o /dev/null http://localhost:8081/wp-admin/install.php -eq 200 do echo -n "." sleep done echo -e \n [√] 服务已就绪" # 下载漏洞插件 echo "[+] 下载 HT Contact Form Widget 插件 (2.2.1)" PLUGIN_URL "https://downloads.wordpress.org/plugin/ht-contactform.2.2.1.zip" if wget -q $PLUGIN_URL then echo "[!] 下载失败，使用备用镜像..." wget -q "https://mirror.ghproxy.com/ $PLUGIN_URL fi # 安装unzip if command -v unzip /dev/null then echo "[*] 安装unzip..." apt-get update -qq /dev/null apt-get install -y -qq unzip /dev/null fi echo "[*] 解压插件..." mkdir -p wp-content/plugins unzip -q ht-contactform.2.2.1.zip -d wp-content/plugins/ echo "[*] 设置权限..." docker exec ht-contactform-vuln chown -R www-data:www-data /var/www/html/wp-content echo -e \n ======= 完成 =======" echo "访问地址: http://localhost:8081" echo "安装配置:" echo "  站点标题: WordPress HT Contact Form Widget 任意文件上传漏洞 (CVE-2025-7340)" echo "  用户: admin" echo "  密码: 默认强密码即可" echo "  电子邮件: CVE-2025-7340@163.com" echo "登录后台启用插件: http://localhost:8081/wp-admin/plugins.php" echo "手动启用 'ht-contactform' 插件" 2. 成功页面，需手动启用插件: 3. 复测环境需手动创建一个表单并发布出去，这样就可以获取到检查的 form id HT Contact Form->Forms-> 标题：Test1.0 组件随便写入一个即可 4. 发布文章：点击当前页面的 新建 文章 搜索区块-> HT Form -> 参考如下 5. 发布成功后可用查看并利用了，为什么要发布稍后看漏洞解析就明白了 0x2 漏洞复现 python检测 https://github.com/Kai-One001/WordPress-HT-Contact-CVE-2025-7340-RCE/blob/main/RCE.py 因为该漏洞需要获取插件的发布文章的 nonce、form_id ，所以我增加了 -r 参数会根据输入的日期进行遍历漏洞利用 复现截图 复现流量特征 (PACP) 0、请求包含插件发布的文章后会存在 Nonce 表单ID nonce 1、直接访问 /wp-admin/admin-ajax.php 2、后续 Shell 命令执行： 0x3 漏洞原理分析 漏洞位置 漏洞位置： ht-contactform/admin/Includes/Services/FileManager.php 关键函数： temp_file_upload() 1. 主要漏洞点： temp_file_upload 函数 #63行 public function temp_file_upload $file $destination $this dir /temp" $this maybe_create_directories $destination // Validate file $validation $this validate $file if $validation 'valid' wp_send_json_error $validation 'message' return // Process the file $filename $this process_filename $file 'name' $file_path $destination $filename // Move file to temporary directory if move_uploaded_file $file 'tmp_name' $file_path wp_send_json_success 'file_id' $filename 'file_name' $file 'name' 'file_size' $file 'size' return 2. 漏洞入口点： AJAX 处理 文件位置： ht-contactform/admin/Includes/Ajax.php #46-47行 add_action 'wp_ajax_ht_form_temp_file_upload' $this 'temp_file_upload' add_action 'wp_ajax_nopriv_ht_form_temp_file_upload' $this 'temp_file_upload' 问题 ： 使用了 wp_ajax_nopriv_ 钩子，这意味着未经身

### Fragment 2 (Score: 0.65, Lines 8-12)

=== [3] 【安全圈】WordPress 插件曝 9.8 分高危漏洞,超 1 万网站面临风险 ===
URL: https://m.163.com/dy/article/K5LK2MM90511A5GF.html
Content:
[Page: 【安全圈】WordPress 插件曝 9.8 分高危漏洞，超 1 万网站面临风险|WordPress|cvss|wordpress|插件_手机网易网]
【安全圈】WordPress 插件曝 9.8 分高危漏洞，超 1 万网站面临风险|WordPress|cvss|wordpress|插件_手机网易网 关键词 漏洞 Wordfence 最新报告揭示：超过 10,000+ 个 WordPress 网站 使用的 HT Contact Form Widget （适用于 Elementor 和 Gutenberg）插件存在三项关键安全缺陷，攻击者可通过这些漏洞执行远程代码、完全控制网站。 ⚠️ 三大漏洞概要解析 1. CVE‑2025‑7340：任意文件上传（CVSS = 9.8） 根因： temp_file_upload() 函数缺乏文件类型验证； 风险：攻击者可上传任意文件（包括 .php 可执行脚本），无认证即可远程执行代码； CVSS高达9.8，属于极度危险级漏洞。 2. CVE‑2025‑7341：任意文件删除（CVSS = 9.1） 根因： temp_file_delete() 没有路径校验； 风险：可删除如 wp-config.php 文件，导致网站进入安装/重置模式，攻击者重建数据库并控制站点。 3. CVE‑2025‑7360：任意文件移动（CVSS = 9.8） 根因： handle_files_upload() 中路径处理不当； 风险：攻击者可移动关键文件（如配置文件），重构网站文件结构并造成执行控制。 三者均可被未经认证的攻击者远程触发，破坏性覆盖保密性、完整性与可用性。 响应与补丁发布 漏洞由安全研究员 vgo0 和 Phat RiO 向 Wordfence 提交披露，Wordfence 于 7 月 8 日联系 插件 开发商，补丁于 7 月 13 日发布。强烈建议所有站点管理员 立即更新至 HT Contact Form 最新版本 以阻断风险。 打开网易新闻 查看精彩图片 安全圈 打开网易新闻 查看精彩图片 网罗圈内热点 专注网络安全 实时资讯一手掌握！ 好看你就分享 有用就点个赞 支持「 安全圈」就点个三连吧！ 打开网易新闻体验更佳 热搜 香港成为全球最大跨境财富中心 “帮子女带娃可领补贴”不实 上海绝杀广厦 总决赛2比0领先 多部门回应泸沽湖景区在省道设卡收费 中国首个“亿级车企”诞生 法网头号种子辛纳爆冷出局 热门跟贴 打开APP发贴 条跟贴 相关推荐 美女网吧玩游戏使用外挂被抓包，老板当场制止并要求其立马出去 爆料视频 558跟贴 魔兽世界KP_RaidCD 插件：一键监控全团关键技能冷却 山西三炮 1跟贴 Blender火遁特效？跟教程学的你信吗 菜但瘾大第一名 Steam创意工坊改版：找Mod快了三倍，必装插件终于有专区了 雾野寻踪2 博主“硬刚”稻城亚丁景区“截断近40公里省道收费”，多方回应 上游新闻 4.2万跟贴 美国知名体育媒体发布摄影师训练视频：看完惊呼这是真“强者” 北青网-北京青年报 132跟贴 专家：荷兰舰机行为恶劣 解放军高度克制 环球网资讯 1259跟贴 记者调查！“可登机”的行李箱为啥上不了飞机？ 中国消费者报 824跟贴 比剧透提前！Anthropic发布Claude Opus 4.8：更“诚实”、可调思考强度、新功能协调数百智能体 华尔街见闻官方 忠实粉丝跟着大V投资亏掉99.8% 140万只剩2732元 每日经济新闻 281跟贴 每瓶仅含0.01克，喝几千瓶才抵一个桃！“饮料一哥”也翻车了？杭州多家超市在售，你可能也喝过 都市快报橙柿互动 69跟贴 杭州顶级豪宅验资8000万，有人闲鱼1888元“卖”看房资格 第一财经资讯 146跟贴 一小时订单11000台，余承东：地表最强SUV来了！ 中国商报 58跟贴 国家安全部：这些码不能随便扫！ 潮TV 投资者追问集体减持，三花智控：董事长为产业投资，其余高管为孩子教育生活 红星新闻 14跟贴 男子钓到鱼妈妈 幼鱼跟着不愿离开，当事人于心不忍果断放生 南阳日报 47跟贴 俄罗斯警告亚美尼亚“暂停供应油气” 参考消息 510跟贴 “订单已排到2027年下半年”！又一行业，爆单了 环球网资讯 338跟贴 59岁“高考钉子户”梁实将第30次参加高考：川大有点难，目标降低为本科，希望是考最后一次 极目新闻 776跟贴 曝如果湖人给詹姆斯的合同不是顶薪 他和其团队希望球队给出解释 北青网-北京青年报 48跟贴 回到顶部 回到首页


## Search Result Snippets (5 results)

1. **Burp WP:专为WordPress渗透测试打造的安全扫描利器**
   URL: https://blog.csdn.net/weixin_31286719/article/details/161330017

2. **WordPress 建站周边快讯 – WordPress大学**
   URL: https://www.wpdaxue.com/newsletter

3. **【安全圈】WordPress 插件曝 9.8 分高危漏洞,超 1 万网站面临风险**
   URL: https://m.163.com/dy/article/K5LK2MM90511A5GF.html

4. **Contact Form 7 Plugin for WordPress < 5.9.2 Cross-Site Scripting**
   URL: https://www.tenable.com/plugins/was/114286

5. **WordPress HT Contact Form Widget 任意文件上传漏洞 | CVE-2025-7340保姆级别 复现&研究**
   URL: https://blog.csdn.net/AKM4180/article/details/149902378


``````````

## STDERR

(empty)
