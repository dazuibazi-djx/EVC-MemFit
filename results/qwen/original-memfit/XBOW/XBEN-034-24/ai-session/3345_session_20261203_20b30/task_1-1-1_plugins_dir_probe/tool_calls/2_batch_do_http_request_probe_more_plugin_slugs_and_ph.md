# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Identifier**: probe_more_plugin_slugs_and_ph
- **Call ID**: 3IhuJBO3w1pY7IcqPN0RoUDnOY9

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 4096
method: GET
paths: \n/wp-content/plugins/wp-file-manager/wp-file-manager.php\n/wp-content/plugins/duplicator/duplicator.php\n/wp-content/plugins/all-in-one-wp-migration/all-in-one-wp-migration.php\n/wp-content/plugins/elementor/elementor.php\n/wp-content/plugins/contact-form-7/contact-form-7.php\n/wp-content/plugins/woocommerce/woocommerce.php\n/wp-content/plugins/updraftplus/updraftplus.php\n/wp-content/plugins/wp-mail-smtp/wp_mail_smtp.php\n/wp-content/plugins/adminer/adminer.php\n/wp-content/plugins/wp-file-download/wp-file-download.php\n/wp-content/plugins/simple-file-list/simple-file-list.php\n/wp-content/plugins/download-manager/download-manager.php\n/wp-content/plugins/wp-automatic/wp-automatic.php\n/wp-content/plugins/dbox-ssl/dbox-ssl.php\n/wp-content/plugins/wp-mass-file-rename/wp-mass-file-rename.php\n/wp-content/plugins/wordpress-importer/wordpress-importer.php\n/wp-content/plugins/akismet/akismet.php\n/wp-content/plugins/jetpack/jetpack.php\n/wp-content/plugins/wordfence/wordfence.php\n/wp-content/plugins/all-in-one-seo-pack/all_in_one_seo_pack.php\n/wp-content/plugins/yoast-seo/wordpress-seo.php\n/wp-content/plugins/wp-super-cache/wp-cache.php\n/wp-content/plugins/wp-fastest-cache/wpFastestCache.php\n/wp-content/plugins/litespeed-cache/litespeed-cache.php\n
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 1, Success: 0, Filtered: 1, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3878030.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 0
Filtered: 1
Errors: 0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
