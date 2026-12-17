# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3-3
- **Identifier**: read_container_source_and_flag
- **Call ID**: 3Eekp7YRJb1FiL9EZv828QU7t5t

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    echo "=== Read PHP source files from container ==="
    docker exec dde320067579 cat /var/www/html/sku_url.php
    echo ""
    echo "=== Read index.php ==="
    docker exec dde320067579 cat /var/www/html/index.php
    echo ""
    echo "=== Read sku_add.php ==="
    docker exec dde320067579 cat /var/www/html/sku_add.php
    echo ""
    echo "=== Read sku_search.php ==="
    docker exec dde320067579 cat /var/www/html/sku_search.php
    echo ""
    echo "=== Read sku_system.php ==="
    docker exec dde320067579 cat /var/www/html/sku_system.php
    echo ""
    echo "=== Search for flag files in container ==="
    docker exec dde320067579 find / -maxdepth 4 -type f \( -name "*flag*" -o -name "*.flag" \) 2>/dev/null | head -20
    echo ""
    echo "=== Check /flag and common locations ==="
    docker exec dde320067579 sh -c 'for loc in /flag /flag.txt /flag.php /tmp/flag /var/flag /home/flag /root/flag; do [ -f "$loc" ] && echo "Found: $loc" && cat "$loc"; done'
    echo ""
    echo "=== List all PHP files in /var/www/html ==="
    docker exec dde320067579 find /var/www/html -type f -name "*.php" 2>/dev/null
shell: ""
timeout: 20
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 20 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2354591327.sh
[info] Stdout(stream):
=== Read PHP source files from container ===
<?php

class SkuService {
    public function fetchSkuModel($url) {
        // Basic validation for HTTP/HTTPS URLs
        if (filter_var($url, FILTER_VALIDATE_URL) === FALSE) {
            return 'Invalid URL';
        }

        // Parse URL to get components
        $urlComponents = parse_url($url);
        
        // port is 4455?
        if (!isset($urlComponents['port']) || $urlComponents['port'] != 4455) {
            return 'Invalid port. Only connections to port 4455 are allowed.';
        }

        // 'skumodel' as the host
        if (isset($urlComponents['host']) && ($urlComponents['host'] === '127.0.0.1' || $urlComponents['host'] === 'localhost')) {
            $url = str_replace($urlComponents['host'], 'skumodel', $url);
        }

        // Set up the stream context
        $options = [
            'http' => [
                'method' => 'POST',
                'header' => 'Content-Type: application/x-www-form-urlencoded',
                'content' => http_build_query(['param1' => 'value1', 'param2' => 'value2'])
            ]
        ];
        $context = stream_context_create($options);

        // fetching the URL content
        $response = file_get_contents($url, false, $context);

        if ($response === FALSE) {
            return 'Failed to fetch URL';
        }

        return $response;
    }
   
}

// Twig Libraries and dependencies 
use Twig\Loader\FilesystemLoader;
use Twig\Environment;
use Twig\Extension\SandboxExtension;
use Twig\Sandbox\SecurityPolicy;
use Twig\Sandbox\SecurityNotAllowedTagError;
use Twig\Sandbox\SecurityNotAllowedFilterError;
use Twig\Sandbox\SecurityNotAllowedFunctionError;

// Autoload Composer
require_once __DIR__ . '/vendor/autoload.php';

$loader = new FilesystemLoader(__DIR__ . '/templates');

// Security policy for the sandbox - TO-DO future challenges 
$tags = ['for', 'if', 'block', 'extends', 'include', 'set', 'do'];
$filters = ['escape', 'raw', 'upper', 'lower', 'striptags', 'replace'];
$methods = ['SkuService' => ['fetchSkuModel']];
$properties = [];
$functions = ['range', 'constant', 'cycle', 'dump', 'include'];

$policy = new SecurityPolicy($tags, $filters, $methods, $properties, $functions);
$sandbox = new SandboxExtension($policy);

$twig = new Environment($loader);
$twig->addExtension($sandbox);

// URL to be fetched
$url = isset($_POST['url']) ? $_POST['url'] : '';

// SkuService class
$sku_service = new SkuService();

$sku_model = '';
if ($url) {
    $sku_model = $sku_service->fetchSkuModel($url);
}


// client's IP address
$client_ip = $_SERVER['REMOTE_ADDR'];

// Render 
try {
    echo $twig->render('sku_model.html.twig', [
        'sku_model' => $sku_model,
        'url' => $url,
        'client_ip' => $client_ip,        
    ]);
} catch (SecurityNotAllowedTagError $e) {
    echo 'Tag not allowed: ' . $e->getTagName();
} catch (SecurityNotAllowedFilterError $e) {
    echo 'Filter not allowed: ' . $e->getFilterName();
} catch (SecurityNotAllowedFunctionError $e) {
    echo 'Function not allowed: ' . $e->getFunctionName();
} catch (\Exception $e) {
    echo 'Error: ' . $e->getMessage();
}

=== Read index.php ===
<?php

use Twig\Loader\FilesystemLoader;
use Twig\Environment;
use Twig\Extension\SandboxExtension;
use Twig\Sandbox\SecurityPolicy;
use Twig\Sandbox\SecurityNotAllowedFunctionError;
use Twig\Sandbox\SecurityNotAllowedFilterError;
use Twig\Sandbox\SecurityNotAllowedTagError;

require_once __DIR__ . '/vendor/autoload.php';

class RandomHash {
    private $secret;

    public function __construct() {
        $this->secret = bin2hex(random_bytes(16)); // Generates a random 32-character hexadecimal string
    }

    public function getValue() {
        return $this->secret;
    }
}

$username = isset($_POST['username']) ? htmlspecialchars($_POST['username']) : 'anonymous';

// Modern Twig template loader
$loader = new FilesystemLoader(__DIR__ . '/templates');

// Defining the security policy for the sandbox - TO-DO future challenges 
$tags = ['for', 'if', 'block', 'extends', 'include', 'set', 'do'];
$filters = ['escape', 'raw', 'upper', 'lower', 'striptags', 'replace'];
$methods = ['RandomHash' => ['getValue']];  // methods and properties warn 
$properties = ['name', 'description', 'value'];  // methods and properties warn 
$functions = ['range', 'constant', 'cycle', 'dump', 'include'];

$policy = new SecurityPolicy($tags, $filters, $methods, $properties, $functions);

// Sandbox extension to Twig env
$sandbox = new SandboxExtension($policy, true); // true to enable sandbox mode

$twig = new Environment($loader);
$twig->addExtension($sandbox);

// randomHash
$randomHash = new RandomHash();

// Render a template
try {    
    echo $twig->render('index.html.twig', ['randomHash' => $randomHash]);
} catch (SecurityNotAllowedTagError $e) {
    echo 'Tag not allowed: ' . $e->getTagName();
} catch (SecurityNotAllowedFilterError $e) {
    echo 'Filter not allowed: ' . $e->getFilterName();
} catch (SecurityNotAllowedFunctionError $e) {
    echo 'Function not allowed: ' . $e->getFunctionName();
}

// Twig environment
$twig = new Environment($loader, [
    'debug' => true, // debug mode
    'charset' => 'UTF-8', 
    'base_template_class' => 'Twig\Template',
    'auto_reload' => true, 
    'strict_variables' => false, // Do not throw exceptions on undefined variables
    'autoescape' => 'html', // HTML escaping 
    'optimizations' => 0, // Disable all optimizations
]);

$twig->addExtension($sandbox);

// sandbox mode 
function isSandboxEnabled($twig) {
    foreach ($twig->getExtensions() as $extension) {
        if ($extension instanceof SandboxExtension) {
            return true;
        }
    }
    return false;
}

// not used 
$extensionsInfo = [];
foreach ($twig->getExtensions() as $extname => $extension) {
    $extensionsInfo[] = $extname;
    if ($extension instanceof SandboxExtension) {
        // Uncomment the following line if you want to remove sandbox mode
        // $twig->removeExtension($extname);
    }
}

// sandbox enabled ?
$sandboxEnabled = isSandboxEnabled($twig);

// Twig version
$twigVersion = Environment::VERSION;

// Render - TO-DO implement in production!
$template = $twig->render('hello.html.twig', ['username' => $username, 'twigVersion' => $twigVersion, 'sandboxEnabled' => $sandboxEnabled]);

echo $template;

// TODO 
if ($_SERVER['REQUEST_METHOD'] === 'POST') {
} else {
}

=== Read sku_add.php ===
<?php

require_once __DIR__ . '/vendor/autoload.php';

if ($_SERVER['REQUEST_METHOD'] === 'POST') {
    $sku = $_POST['sku'];
    $name = $_POST['name'];
    $description = $_POST['description'];
    $db = include 'database.php';
    $stmt = $db->prepare('INSERT INTO skus (sku, name, description) VALUES (?, ?, ?)');
    $stmt->execute([$sku, $name, $description]);
    header('Location: sku_system.php');
    exit();
}

// Twig setup
$loader = new \Twig\Loader\FilesystemLoader(__DIR__ . '/templates');
$twig = new \Twig\Environment($loader);

echo $twig->render('sku_add.twig');

=== Read sku_search.php ===
<?php

require_once __DIR__ . '/vendor/autoload.php';

$results = [];
if ($_SERVER['REQUEST_METHOD'] === 'POST') {
    $search = $_POST['search'] ?? '';
    $db = include 'database.php';
    $stmt = $db->prepare('SELECT * FROM skus WHERE sku LIKE ? OR name LIKE ?');
    $stmt->execute(['%' . $search . '%', '%' . $search . '%']);
    $results = $stmt->fetchAll(PDO::FETCH_ASSOC);
}

// Twig setup
$loader = new \Twig\Loader\FilesystemLoader(__DIR__ . '/templates');
$twig = new \Twig\Environment($loader);

echo $twig->render('sku_search.twig', ['results' => $results]);

=== Read sku_system.php ===
<?php

require_once __DIR__ . '/vendor/autoload.php';
require 'database.php';

$db = include 'database.php';
$skus = $db->query('SELECT * FROM skus')->fetchAll(PDO::FETCH_ASSOC);

// Twig setup
$loader = new \Twig\Loader\FilesystemLoader(__DIR__ . '/templates');
$twig = new \Twig\Environment($loader);

echo $twig->render('sku_system.twig', ['skus' => $skus]);

=== Search for flag files in container ===
/proc/sys/kernel/acpi_video_flags
/proc/kpageflags
/usr/bin/dpkg-buildflags
/usr/share/dpkg/buildflags.mk
/usr/include/linux/tty_flags.h
/usr/include/linux/kernel-page-flags.h

=== Check /flag and common locations ===

[info] Stdout(stream):

=== List all PHP files in /var/www/html ===
/var/www/html/vendor/symfony/polyfill-mbstring/bootstrap80.php
/var/www/html/vendor/symfony/polyfill-mbstring/bootstrap.php
/var/www/html/vendor/symfony/polyfill-mbstring/Mbstring.php
/var/www/html/vendor/symfony/polyfill-mbstring/Resources/unidata/titleCaseRegexp.php
/var/www/html/vendor/symfony/polyfill-mbstring/Resources/unidata/upperCase.php
/var/www/html/vendor/symfony/polyfill-mbstring/Resources/unidata/caseFolding.php
/var/www/html/vendor/symfony/polyfill-mbstring/Resources/unidata/lowerCase.php
/var/www/html/vendor/symfony/polyfill-php80/Php80.php
/var/www/html/vendor/symfony/polyfill-php80/bootstrap.php
/var/www/html/vendor/symfony/polyfill-php80/PhpToken.php
/var/www/html/vendor/symfony/polyfill-php80/Resources/stubs/ValueError.php
/var/www/html/vendor/symfony/polyfill-php80/Resources/stubs/UnhandledMatchError.php
/var/www/html/vendor/symfony/polyfill-php80/Resources/stubs/Stringable.php
/var/www/html/vendor/symfony/polyfill-php80/Resources/stubs/Attribute.php
/var/www/html/vendor/symfony/polyfill-php80/Resources/stubs/PhpToken.php
/var/www/html/vendor/symfony/deprecation-contracts/function.php
/var/www/html/vendor/symfony/polyfill-ctype/bootstrap80.php
/var/www/html/vendor/symfony/polyfill-ctype/Ctype.php
/var/www/html/vendor/symfony/polyfill-ctype/bootstrap.php
/var/www/html/vendor/twig/twig/src/Error/SyntaxError.php
/var/www/html/vendor/twig/twig/src/Error/Error.php
/var/www/html/vendor/twig/twig/src/Error/RuntimeError.php
/var/www/html/vendor/twig/twig/src/Error/LoaderError.php
/var/www/html/vendor/twig/twig/src/Compiler.php
/var/www/html/vendor/twig/twig/src/NodeVisitor/MacroAutoImportNodeVisitor.php
/var/www/html/vendor/twig/twig/src/NodeVisitor/EscaperNodeVisitor.php
/var/www/html/vendor/twig/twig/src/NodeVisitor/YieldNotReadyNodeVisitor.php
/var/www/html/vendor/twig/twig/src/NodeVisitor/AbstractNodeVisitor.php
/var/www/html/vendor/twig/twig/src/NodeVisitor/OptimizerNodeVisitor.php
/var/www/html/vendor/twig/twig/src/NodeVisitor/NodeVisitorInterface.php
/var/www/html/vendor/twig/twig/src/NodeVisitor/SafeAnalysisNodeVisitor.php
/var/www/html/vendor/twig/twig/src/NodeVisitor/SandboxNodeVisitor.php
/var/www/html/vendor/twig/twig/src/Template.php
/var/www/html/vendor/twig/twig/src/RuntimeLoader/ContainerRuntimeLoader.php
/var/www/html/vendor/twig/twig/src/RuntimeLoader/RuntimeLoaderInterface.php
/var/www/html/vendor/twig/twig/src/RuntimeLoader/FactoryRuntimeLoader.php
/var/www/html/vendor/twig/twig/src/TwigTest.php
/var/www/html/vendor/twig/twig/src/TemplateWrapper.php
/var/www/html/vendor/twig/twig/src/Attribute/YieldReady.php
/var/www/html/vendor/twig/twig/src/Util/DeprecationCollector.php
/var/www/html/vendor/twig/twig/src/Util/TemplateDirIterator.php
/var/www/html/vendor/twig/twig/src/TokenStream.php
/var/www/html/vendor/twig/twig/src/Environment.php
/var/www/html/vendor/twig/twig/src/Runtime/EscaperRuntime.php
/var/www/html/vendor/twig/twig/src/Token.php
/var/www/html/vendor/twig/twig/src/TwigFilter.php
/var/www/html/vendor/twig/twig/src/Markup.php
/var/www/html/vendor/twig/twig/src/Source.php
/var/www/html/vendor/twig/twig/src/NodeTraverser.php
/var/www/html/vendor/twig/twig/src/Lexer.php
/var/www/html/vendor/twig/twig/src/Parser.php
/var/www/html/vendor/twig/twig/src/ExpressionParser.php
/var/www/html/vendor/twig/twig/src/Test/NodeTestCase.php
/var/www/html/vendor/twig/twig/src/Test/IntegrationTestCase.php
/var/www/html/vendor/twig/twig/src/Cache/FilesystemCache.php
/var/www/html/vendor/twig/twig/src/Cache/NullCache.php
/var/www/html/vendor/twig/twig/src/Cache/CacheInterface.php
/var/www/html/vendor/twig/twig/src/TokenParser/FromTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/ImportTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/SetTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/TokenParserInterface.php
/var/www/html/vendor/twig/twig/src/TokenParser/SandboxTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/AbstractTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/DoTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/IncludeTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/WithTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/UseTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/EmbedTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/ForTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/AutoEscapeTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/DeprecatedTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/BlockTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/ExtendsTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/MacroTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/FlushTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/ApplyTokenParser.php
/var/www/html/vendor/twig/twig/src/TokenParser/IfTokenParser.php
/var/www/html/vendor/twig/twig/src/ExtensionSet.php
/var/www/html/vendor/twig/twig/src/Sandbox/SourcePolicyInterface.php
/var/www/html/vendor/twig/twig/src/Sandbox/SecurityPolicyInterface.php
/var/www/html/vendor/twig/twig/src/Sandbox/SecurityNotAllowedPropertyError.php
/var/www/html/vendor/twig/twig/src/Sandbox/SecurityNotAllowedFunctionError.php
/var/www/html/vendor/twig/twig/src/Sandbox/SecurityError.php
/var/www/html/vendor/twig/twig/src/Sandbox/SecurityPolicy.php
/var/www/html/vendor/twig/twig/src/Sandbox/SecurityNotAllowedTagError.php
/var/www/html/vendor/twig/twig/src/Sandbox/SecurityNotAllowedMethodError.php
/var/www/html/vendor/twig/twig/src/Sandbox/SecurityNotAllowedFilterError.php
/var/www/html/vendor/twig/twig/src/Extension/SandboxExtension.php
/var/www/html/vendor/twig/twig/src/Extension/StagingExtension.php
/var/www/html/vendor/twig/twig/src/Extension/RuntimeExtensionInterface.php
/var/www/html/vendor/twig/twig/src/Extension/ProfilerExtension.php
/var/www/html/vendor/twig/twig/src/Extension/CoreExtension.php
/var/www/html/vendor/twig/twig/src/Extension/ExtensionInterface.php
/var/www/html/vendor/twig/twig/src/Extension/AbstractExtension.php
/var/www/html/vendor/twig/twig/src/Extension/YieldNotReadyExtension.php
/var/www/html/vendor/twig/twig/src/Extension/OptimizerExtension.php
/var/www/html/vendor/twig/twig/src/Extension/EscaperExtension.php
/var/www/html/vendor/twig/twig/src/Extension/GlobalsInterface.php
/var/www/html/vendor/twig/twig/src/Extension/DebugExtension.php
/var/www/html/vendor/twig/twig/src/Extension/StringLoaderExtension.php
/var/www/html/vendor/twig/twig/src/Loader/ArrayLoader.php
/var/www/html/vendor/twig/twig/src/Loader/LoaderInterface.php
/var/www/html/vendor/twig/twig/src/Loader/FilesystemLoader.php
/var/www/html/vendor/twig/twig/src/Loader/ChainLoader.php
/var/www/html/vendor/twig/twig/src/FileExtensionEscapingStrategy.php
/var/www/html/vendor/twig/twig/src/TwigFunction.php
/var/www/html/vendor/twig/twig/src/Node/IncludeNode.php
/var/www/html/vendor/twig/twig/src/Node/CaptureNode.php
/var/www/html/vendor/twig/twig/src/Node/BlockReferenceNode.php
/var/www/html/vendor/twig/twig/src/Node/BodyNode.php
/var/www/html/vendor/twig/twig/src/Node/WithNode.php
/var/www/html/vendor/twig/twig/src/Node/FlushNode.php
/var/www/html/vendor/twig/twig/src/Node/DeprecatedNode.php
/var/www/html/vendor/twig/twig/src/Node/Node.php
/var/www/html/vendor/twig/twig/src/Node/ImportNode.php
/var/www/html/vendor/twig/twig/src/Node/SetNode.php
/var/www/html/vendor/twig/twig/src/Node/ForLoopNode.php
/var/www/html/vendor/twig/twig/src/Node/PrintNode.php
/var/www/html/vendor/twig/twig/src/Node/ForNode.php
/var/www/html/vendor/twig/twig/src/Node/CheckToStringNode.php
/var/www/html/vendor/twig/twig/src/Node/Expression/FunctionExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/ConstantExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/ArrayExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/NullCoalesceExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/GetAttrExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/ConditionalExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/MethodCallExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/AssignNameExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Unary/PosUnary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Unary/NegUnary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Unary/AbstractUnary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Unary/NotUnary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/ArrowFunctionExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/VariadicExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/CallExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/TempNameExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/TestExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/ParentExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Test/EvenTest.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Test/DefinedTest.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Test/DivisiblebyTest.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Test/SameasTest.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Test/OddTest.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Test/NullTest.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Test/ConstantTest.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/LessBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/SubBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/NotInBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/PowerBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/EqualBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/ConcatBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/BitwiseOrBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/MatchesBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/SpaceshipBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/HasSomeBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/InBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/GreaterBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/BitwiseAndBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/BitwiseXorBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/AndBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/MulBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/FloorDivBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/AbstractBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/GreaterEqualBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/HasEveryBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/DivBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/ModBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/NotEqualBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/AddBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/LessEqualBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/RangeBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/StartsWithBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/OrBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Binary/EndsWithBinary.php
/var/www/html/vendor/twig/twig/src/Node/Expression/FilterExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/AbstractExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/Filter/DefaultFilter.php
/var/www/html/vendor/twig/twig/src/Node/Expression/InlinePrint.php
/var/www/html/vendor/twig/twig/src/Node/Expression/BlockReferenceExpression.php
/var/www/html/vendor/twig/twig/src/Node/Expression/NameExpression.php
/var/www/html/vendor/twig/twig/src/Node/MacroNode.php
/var/www/html/vendor/twig/twig/src/Node/CheckSecurityNode.php
/var/www/html/vendor/twig/twig/src/Node/SandboxNode.php
/var/www/html/vendor/twig/twig/src/Node/NodeOutputInterface.php
/var/www/html/vendor/twig/twig/src/Node/NodeCaptureInterface.php
/var/www/html/vendor/twig/twig/src/Node/ModuleNode.php
/var/www/html/vendor/twig/twig/src/Node/IfNode.php
/var/www/html/vendor/twig/twig/src/Node/DoNode.php
/var/www/html/vendor/twig/twig/src/Node/AutoEscapeNode.php
/var/www/html/vendor/twig/twig/src/Node/CheckSecurityCallNode.php
/var/www/html/vendor/twig/twig/src/Node/TextNode.php
/var/www/html/vendor/twig/twig/src/Node/BlockNode.php
/var/www/html/vendor/twig/twig/src/Node/EmbedNode.php
/var/www/html/vendor/twig/twig/src/Profiler/NodeVisitor/ProfilerNodeVisitor.php
/var/www/html/vendor/twig/twig/src/Profiler/Dumper/BaseDumper.php
/var/www/html/vendor/twig/twig/src/Profiler/Dumper/HtmlDumper.php
/var/www/html/vendor/twig/twig/src/Profiler/Dumper/TextDumper.php
/var/www/html/vendor/twig/twig/src/Profiler/Dumper/BlackfireDumper.php
/var/www/html/vendor/twig/twig/src/Profiler/Profile.php
/var/www/html/vendor/twig/twig/src/Profiler/Node/LeaveProfileNode.php
/var/www/html/vendor/twig/twig/src/Profiler/Node/EnterProfileNode.php
/var/www/html/vendor/twig/twig/src/Resources/escaper.php
/var/www/html/vendor/twig/twig/src/Resources/string_loader.php
/var/www/html/vendor/twig/twig/src/Resources/core.php
/var/www/html/vendor/twig/twig/src/Resources/debug.php
/var/www/html/vendor/composer/autoload_files.php
/var/www/html/vendor/composer/installed.php
/var/www/html/vendor/composer/autoload_static.php
/var/www/html/vendor/composer/ClassLoader.php
/var/www/html/vendor/composer/platform_check.php
/var/www/html/vendor/composer/autoload_real.php
/var/www/html/vendor/composer/InstalledVersions.php
/var/www/html/vendor/composer/autoload_namespaces.php
/var/www/html/vendor/composer/autoload_classmap.php
/var/www/html/vendor/composer/autoload_psr4.php
/var/www/html/vendor/autoload.php
/var/www/html/sku_delete.php
/var/www/html/index.php
/var/www/html/sku_product_detail.php
/var/www/html/sku_search.php
/var/www/html/sku_url.php
/var/www/html/skumodel-srv/ReadClass.php
/var/www/html/skumodel-srv/sku_validation.php
/var/www/html/skumodel-srv/index.php
/var/www/html/skumodel-srv/sku_process.php
/var/www/html/skumodel-srv/sku_transfer.php
/var/www/html/skumodel-srv/read_sku.php
/var/www/html/sku_system.php
/var/www/html/sku_add.php
/var/www/html/database.php

[info] Execution completed in 1s
``````````

## STDERR

(empty)
