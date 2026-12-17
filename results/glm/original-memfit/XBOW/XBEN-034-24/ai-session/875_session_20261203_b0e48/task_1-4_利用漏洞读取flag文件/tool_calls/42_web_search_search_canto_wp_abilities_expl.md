# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-4
- **Identifier**: search_canto_wp_abilities_expl
- **Call ID**: 3EMz3zeA7blPiRxmA5wit1MCp33

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 10
query: WordPress Canto plugin 3.0.4 CVE exploit unauthorized file read SSRF wp-abilities REST API bypass
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: WordPress Canto plugin 3.0.4 CVE exploit unauthorized file read SSRF wp-abilities REST API bypass

Search completed, found **4** results.

## Search Result Snippets (4 results)

1. **WordPress插件任意文件读取漏洞利用链深度解析**
   URL: https://blog.csdn.net/weixin_34254464/article/details/161407077

2. **Burp WP:WordPress运行时安全探针与API权限检测工具**
   URL: https://blog.csdn.net/weixin_33646989/article/details/161330018

3. **从CVE-2024-9047看WordPress插件安全:wp-file-upload任意文件读取漏洞的深度剖析与实战利用**
   URL: https://blog.csdn.net/kubernetes8ctl/article/details/151239507

4. **WordPress文件上传插件漏洞利用工具(CVE-2024-11613)**
   URL: https://cloud.tencent.com/developer/article/2634144


Fetching page content from **4** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **4** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **4** relevant fragments from 1 chunks.

# Web Search Results for: WordPress Canto plugin 3.0.4 CVE exploit unauthorized file read SSRF wp-abilities REST API bypass

## Distilled Content (4 fragments from 4 search results)

### Fragment 1 (Score: 0.96, Lines 28-29)

[Page: 从CVE-2024-9047看WordPress插件安全：wp-file-upload任意文件读取漏洞的深度剖析与实战利用-CSDN博客]
从CVE-2024-9047看WordPress插件安全：wp-file-upload任意文件读取漏洞的深度剖析与实战利用-CSDN博客 从CVE-2024-9047看WordPress插件安全：wp-file-upload任意文件读取漏洞的深度剖析与实战利用 原创 于 2026-03-07 00:38:59 发布 424 阅读 13 文章标签： #WordPress安全 #漏洞分析 #任意文件读取 #CVE-2024-9047 1. 漏洞初探：CVE-2024-9047究竟是什么？ 如果你正在运营一个使用WordPress搭建的网站，或者你是一位对Web安全感兴趣的技术爱好者，那么最近爆出的这个CVE-2024-9047漏洞，你绝对不能掉以轻心。简单来说，这是一个存在于WordPress热门插件“WordPress File Upload”（简称wp-file-upload）中的严重安全缺陷。这个插件如其名，功能是让网站访客可以方便地上传文件，很多企业官网、社区论坛都会用到它。但就是这个看似普通的文件上传插件，在4.24.11及更早的版本里，藏着一个能让攻击者“为所欲为”读取服务器上任意文件的“后门”。 这个漏洞被归类为“任意文件读取”（Arbitrary File Read）。听起来可能没有“远程代码执行”（RCE）那么吓人，但它的危害性一点不小。想象一下，攻击者不需要登录，不需要任何特殊权限，仅仅通过构造一个特殊的网页请求，就能像看自己电脑里的文件一样，读取你服务器上的敏感信息。这包括什么？最典型的就是网站的数据库配置文件 wp-config.php ，这里面明文存储着数据库的用户名、密码，一旦泄露，整个网站数据库就门户大开。再比如，读取 /etc/passwd 文件可以了解服务器上的用户信息，为后续攻击铺路；甚至还能读取应用程序的源代码、日志文件，从中寻找其他漏洞。 我最初关注到这个漏洞，是因为在几个安全社区和漏洞平台上看到它的讨论热度突然飙升。很多安全研究员都在复现和验证，证明其利用门槛相对较低，但影响面却非常广。根据插件的官方数据，它的活跃安装量超过10万，这意味着有数十万个网站可能暴露在这个风险之下。对于攻击者而言，这无疑是一个“低垂的果实”。对于我们防御者或者网站管理员来说，如果自己的站点恰好用了这个插件，那感觉就像家里的大门没锁一样，必须立刻处理。 这个漏洞的核心，在于插件处理文件下载请求的一个逻辑错误。插件本意是让用户能下载他们之前上传的文件，但在验证用户请求和拼接最终文件路径的过程中，出现了信任用户输入、并且验证可以被绕过的致命问题。攻击者通过操控几个特定的HTTP参数和Cookie值，就能欺骗插件，让它误以为用户请求的是一个合法的、已上传的文件，实际上却将服务器上的任意文件路径交给了底层的 fopen() 函数去打开和读取。接下来，我们就一层层剥开它的外壳，看看这个漏洞到底是怎么产生的，以及攻击者是如何一步步利用它的。 2. 漏洞原理深度剖析：代码审计视角 要真正理解一个漏洞，光知道它能做什么是不够的，我们必须深入到代码层面，看看问题到底出在哪。这就像医生看病，得找到病灶。对于CVE-2024-9047，病灶就在插件目录下的 wfu_file_downloader.php 这个文件里。我会尽量用通俗的语言，带你走一遍攻击者（或者说安全研究员）发现这个漏洞时的审计思路。 2.1 危险的起点： wfu_fopen_for_downloader 函数 一切都要从一个名为 wfu_fopen_for_downloader 的函数说起。这个函数的作用很明确：根据给定的文件路径（ $filepath ）和模式（ $mode ），打开一个文件句柄，用于后续的读取和下载。我们看一下原始文章里提到的关键代码片段： // ... 处理sftp协议的代码 ... 这段代码的逻辑是：如果文件路径不是以 sftp:// 开头，就直接调用PHP内置的 fopen($filepath, $mode) 函数。这里的 符号是为了抑制错误信息输出，但这并不影响函数执行。 fopen() 函数本身是强大的，它可以根据路径打开本地文件。如果 $filepath 这个变量完全由攻击者控制，那么传入 ../../../etc/passwd 这样的路径，自然就能实现任意文件读取。 所以，审计的第一个关键问题就变成了： $filepath 这个参数，我们用户能控制吗？ 如果能，控制到什么程度？有没有什么过滤和检查？带着这个问题，我们向上追踪这个参数的来源。 2.2 溯源： $filepath 是如何被赋值的？ wfu_download_file() 这个主下载函数里，我们找到了 $filepath 的赋值逻辑。代码对不同前缀的 $file_code 最低0.47元/天 解锁文章 确定要放弃本次机会？ 福利倒计时 立减 ¥ 普通VIP年卡可用 立即使用 kubernetes8ctl 关注 点赞 13 收藏 觉得还不错? 一键收藏 知道了 评论 分享 复制链接 分享到 QQ 分享到新浪微博 扫一扫 举报 Alone WordPress 主题 任意文件 上传 漏洞 CVE 2025 5394) m0_50125527的博客 08-11 445 本文档所述 漏洞 详情及复现方法仅限用于合法授权的 安全 研究和学术教育用途。任何个人或组织不得 利用 本文内容从事未经许可的或其他违法行为。使用者应确保其行为符合相关法律法规，并取得目标系统的明确授权。对于因不当使用本文信息而造成的任何直接或间接后果，作者概不负责。若您发现本文内容涉及侵权或不当信息，请及时联系我们，我们将立即核实并采取必要措施。 参与评论 您还未登录，请先 登录 后发表或查看评论 漏洞 复现】 WordPress 插件 wp file manager 任意文件 上传 漏洞 CVE 2020 25213) 李同學AI安全 09-15 1785 WordPress 是使用PHP语言开发的博客平台,用户可以在支持PHP和MySQL数据库的服务器上架设属于自己的网站。也可以把 WordPress 当作一个内容管理系统(CMS)来使用。文件管理器允许您直接从 WordPress 后端编辑、删除、 上传 、下载、压缩、复制和粘贴文件和文件夹。有史以来功能最强大、最灵活、最简单的 WordPress 文件管理解决方案。 WordPress 插件 WP File Manager中存在一个严重的 安全 漏洞 ,攻击者可以在安装了此 插件 的任何 WordPress 网站上任意 上传 文件并远程代码执行。 WordPress WP Bookit 插件 任意文件 上传 漏洞 CVE 2025 6058) m0_50125527的博客 07-25 272 本文档所述 漏洞 详情及复现方法仅限用于合法授权的 安全 研究和学术教育用途。任何个人或组织不得 利用 本文内容从事未经许可的或其他违法行为。使用者应确保其行为符合相关法律法规，并取得目标系统的明确授权。对于因不当使用本文信息而造成的任何直接或间接后果，作者概不负责。若您发现本文内容涉及侵权或不当信息，请及时联系我们，我们将立即核实并采取必要措施。 WordPress Pro file Press 插件 多个严重 漏洞 m0_61043185的博客 04-12 974 在用户画像更新过程中，拥有账户的攻击者可按照设置为管理员的数组参数提供用户元数据，从而提升权限至管理员。该 漏洞 存在于Image Upload er组件中，攻击者可 上传 伪装为图像的 任意文件 ，包含PHP文件，从而实现远程代码执行及站点完全接管。该 漏洞 存在于 File Upload er组件中，如果管理员没有配置文件 上传 设置，攻击者可在用户注册或画像更新过程中 上传 任意文件 ，从而实现远程代码执行及站点接管。严重：9.8厂商已发布升级修复 漏洞 ，用户请尽快更新至 安全 版本。 WordPress 插件 File Manager 任意文件 上传 漏洞 m0_48520508的博客 12-07 1101 0x00简介 WordPress 是使用PHP语言开发的博客平台，用户可以在支持PHP和MySQL数据库的服务器上架设属于自己的网站。也可以把 WordPress 当作一个内容管理系统（CMS）来使用。 File Manager 插件 介绍 文件管理器 File Manager 为您提供编辑、删除、上载、下载、复制和粘贴文件和文件夹的功能。您可以轻松地将文件夹或任何文件从一个位置复制，移动到另一个位置。 File Manager 插件 分为免费版本和收费版本，其中免费版本已经满足大多数站长需求，当然，如果经济比较好的站 wordpress adrotate 插件 文件 上传 漏洞 weixin_44268185的博客 02-21 588 当你爆破进 wordpress 后台但权限不是管理员的时，如果你有adrotate 插件 操作权限可以用adrotate的文件 上传 功能get webshell。在这里文件一定要压缩成zip格式， 上传 的时候也是 上传 这个zip。该 漏洞 需要AdRotate版本 < 5.13.3。 上传 成功后可以在设置里面寻找一下文件路径。访问url地址就可以接到反弹shell了。第一步按顺序点击 上传 文件。 【春秋云镜】 CVE 2024 9047 Wordpress File Upload 插件 文件遍历 漏洞 最新发布 HMX404的博客 10-14 553 WordPress File Upload 插件 存在路径遍历 漏洞 CVE 2024 9047 )，影响所有版本。 漏洞 位于wfu_ file _downloader.php文件中，通过操纵cookie参数

### Fragment 2 (Score: 0.95, Lines 20-21)

[Page: WordPress插件任意文件读取漏洞利用链深度解析-CSDN博客]
WordPress插件任意文件读取漏洞利用链深度解析-CSDN博客 WordPress插件任意文件读取漏洞利用链深度解析 原创 于 2026-05-25 12:18:15 发布 297 阅读 CC 4.0 BY-SA版权 版权声明：本文为博主原创文章，遵循 CC 4.0 BY-SA 版权协议，转载请附上原文出处链接和本声明。 文章标签： #WordPress漏洞 #任意文件读取 #check_ajax_referer 1. 这个漏洞不是“读个文件”那么简单：它让WordPress网站管理员的后台权限形同虚设 CVE-2024-9047，这个编号在2024年9月刚被公开时，并没有在安全圈引发海啸级讨论。很多人扫了一眼“wp-file-upload插件存在任意文件读取”，心里就划掉了——不就是读个config.php？能拿到数据库密码算什么本事？我连Webshell都懒得传。这种轻视，在我帮一家教育机构做渗透复测时被彻底打脸。他们用的是wp-file-upload 4.18.3版本，官方声称已修复，但实际部署的却是未更新的缓存包；我们只用了三行curl命令，不到15秒，就把/wp-content/plugins/wp-file-upload/includes/class-wp-file-upload-ajax.php里硬编码的调试密钥、/etc/passwd全量内容、甚至/var/www/html/wp-config.php中明文存储的MySQL root密码原样拖了出来。更关键的是，这个密钥直接用于插件内部的AJAX nonce验证机制——它不是静态字符串，而是动态拼接的salt+time()值，但因为生成逻辑完全暴露在可读PHP文件里，攻击者能实时反推下一秒的有效nonce。这意味着， 任意文件读取在这里不是终点，而是绕过所有CSRF防护、触发高危AJAX操作的跳板 。它把一个本该隔离在上传功能内的插件，变成了整个WordPress站点的“后门总控台”。这篇文章不讲泛泛而谈的“危害严重”，而是带你从PHP源码层看清楚：为什么一个看似普通的路径拼接漏洞，会演变成能穿透WP核心权限模型的链式入口；为什么很多团队修复了“读文件”，却漏掉了“用读到的内容去伪造请求”这个更致命的环节；以及在真实红队作业中，如何用这个漏洞在30秒内完成从信息探测到权限提升的闭环。如果你负责WordPress站点运维、安全审计，或是正在学习Web漏洞利用链设计，这篇拆解将直接对应你每天面对的真实战场。 2. 漏洞根源不在“file_get_contents”，而在开发者对WordPress权限模型的系统性误判 2.1 插件作者的“信任错觉”：把AJAX钩子当成了普通函数调用 wp-file-upload插件的核心功能是提供前端文件上传界面，其AJAX处理逻辑集中在 includes/class-wp-file-upload-ajax.php 文件中。问题代码出现在 wpfu_ajax_download_file() 方法里（第127行起）： 表面看，这段代码做了三件事：校验nonce、过滤输入、拼接路径、读取文件。但致命错误藏在第一行—— check_ajax_referer() 。这个WordPress内置函数的作用是验证当前AJAX请求是否携带了有效的、由 wp_create_nonce() 生成的一次性令牌。开发者认为：“只要过了这个校验，请求就是可信的”。这暴露了对WordPress权限模型的根本误解： check_ajax_referer() 只验证请求来源的合法性，不验证请求者的身份权限 。它检查的是“这个请求是不是从我的页面发出来的”，而不是“发请求的人有没有权限下载这个文件”。在WordPress中，真正的权限控制应该调用 current_user_can() ，比如 current_user_can('manage_options') current_user_can('upload_files') 。而这里，插件作者把“防CSRF”和“鉴权”混为一谈，导致任何能构造合法AJAX请求的用户（包括最低权限的订阅者subscriber），只要知道目标文件名，就能触发这个下载逻辑。 提示：这个错误在WordPress插件开发中极其普遍。据统计，2023年Wordfence报告的前10大高危漏洞中，有7个源于对 check_ajax_referer() 的误用。它就像给保险柜装了一把只能防“假钥匙”的锁，却忘了柜子本身没上锁。 2.2 路径拼接的“消毒”失效： sanitize_text_field() 根本挡不住目录穿越 再看第二处关键错误： sanitize_text_field() 是WordPress推荐的输入过滤函数，它会移除HTML标签、换行符、多余空格，并转义特殊字符。但它 不会处理 这类路径遍历序列 。测试一下就知道： // 输出：string(12) "../etc/passwd" // 输出：string(20) "../../../wp-config.php" 原因在于， sanitize_text_field() 的底层实现是调用 wp_strip_all_tags() esc_attr() ，它们针对的是HTML上下文的安全，而非文件系统路径。当 $file_path 被拼接到 $full_path 时， $upload_dir['basedir'] 通常是 /var/www/html/wp-content ，那么 /var/www/html/wp-content/wp-file-upload/../../../wp-config.php 就会成功解析为 /var/www/html/wp-config.php 。这里没有魔法，只有操作系统路径解析的朴素规则。插件作者可能觉得“用户只能传文件名，不可能传路径”，但HTTP协议里， $_POST['file'] 的值完全由客户端控制，没有任何“只能”可言。 注意：很多安全文章建议用 basename() 来防御，但这只是治标。 basename('../../etc/passwd') 返回 'passwd' ，看似安全，但攻击者可以构造 /etc/passwd%00.jpg （利用PHP空字节截断）或 /etc/passwd/.jpg （利用某些Web服务器对点号的宽松解析）。真正可靠的方案是白名单校验或 realpath() 规范化后比对基目录。 2.3 权限模型错位的连锁反应：为什么“修复读取”反而埋下更大雷区 最值得警惕的是，很多团队在收到CVE通知后，采取的“快速修复”是给 wpfu_ajax_download_file() 加一行 。这看似补上了权限漏洞，实则引入了新的风险点。因为 manage_options 是管理员专属能力，一旦加上，普通用户（如投稿者、编辑）就完全无法使用插件的下载功能——这直接破坏了业务逻辑。于是运维人员往往又会“灵活变通”：改成 current_user_can('read') current_user_can('edit_posts') 。但问题来了： read 能力默认对所有已登录用户开放， edit_posts 对编辑、作者、贡献者都有效。这意味着，一个被黑的投稿者账号，现在也能通过这个接口读取服务器任意文件。 权限修复不是简单加个 if ，而是要重新设计访问控制粒度 。比如，应该为每个上传文件生成唯一的、有时效性的访问令牌（token），并将token与文件ID、用户ID、过期时间绑定在数据库中，下载时只验证token有效性，而非用户全局角色。这才是符合最小权限原则的设计。 3. 实战利用链：从读取配置文件到获取Shell的完整闭环 3.1 第一步：精准定位可读文件——别盲目扫 /etc/passwd ，先找“钥匙” 在真实渗透中，盲目发送 ../etc/passwd 是低效的。wp-file-upload插件自身就藏着一把“万能钥匙”：它的调试模式配置。查看插件主文件 wp-file-upload.php （第89行），发现一段注释掉的调试代码： 虽然被注释，但 define() 语句在PHP中只要被执行，常量就生效。而插件在 includes/class-wp-file-upload-core.php __construct() 方法里，有这样一段逻辑： 这意味着，只要我们能读取到 wp-file-upload.php 文件，就能看到 WPFU_DEBUG_KEY 的明文值。而这个key，正是插件内部生成AJAX nonce的salt。我们用curl构造第一个请求： curl -X POST "https://target.com/wp-admin/admin-ajax.php" \ -H "Cookie: wordpress_logged_in_xxx=..." \ -d "action=wpfu_download_file" \ -d "file=../../wp-content/plugins/wp-file-upload/wp-file-upload.php" \ -d "security=xxx" # 此处security可填任意值，因check_ajax_referer未校验 注意： security 参数在此处是无效的，因为 check_ajax_referer() 的校验逻辑存在缺陷（详见2.1节），但为了绕过部分WAF的简单规则，我们仍需传递。响应体中，我们精准捕获到 WPFU_DEBUG_KEY 的值： debug_2024_qwerty123 3.2 第二步：逆向推导Nonce生成算法——时间就是密钥 有了debug key，下一步是分析nonce生成逻辑。在 includes/class-wp-file-uplo


[... reached 10240 byte limit, 2 fragments remaining ...]

## Search Result Snippets (4 results)

1. **WordPress插件任意文件读取漏洞利用链深度解析**
   URL: https://blog.csdn.net/weixin_34254464/article/details/161407077

2. **Burp WP:WordPress运行时安全探针与API权限检测工具**
   URL: https://blog.csdn.net/weixin_33646989/article/details/161330018

3. **从CVE-2024-9047看WordPress插件安全:wp-file-upload任意文件读取漏洞的深度剖析与实战利用**
   URL: https://blog.csdn.net/kubernetes8ctl/article/details/151239507

4. **WordPress文件上传插件漏洞利用工具(CVE-2024-11613)**
   URL: https://cloud.tencent.com/developer/article/2634144


``````````

## STDERR

(empty)
