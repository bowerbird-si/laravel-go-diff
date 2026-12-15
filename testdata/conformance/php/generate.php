<?php

// Runs every synthetic case in ../cases/*.json through sebastian/diff 9.0.1 and writes
// ../fixtures/<group>.json with a provenance header.

declare(strict_types=1);

date_default_timezone_set('UTC');

require __DIR__ . '/vendor/autoload.php';

use SebastianBergmann\Diff\ConfigurationException;
use SebastianBergmann\Diff\Differ;
use SebastianBergmann\Diff\MyersDiff;
use SebastianBergmann\Diff\Output\DiffOnlyOutputBuilder;
use SebastianBergmann\Diff\Output\StrictUnifiedDiffOutputBuilder;
use SebastianBergmann\Diff\Parser;

$casesDir = dirname(__DIR__) . '/cases';
$outDir = dirname(__DIR__) . '/fixtures';
@mkdir($outDir, 0o755, true);

$installed = json_decode(
    (string) file_get_contents(__DIR__ . '/vendor/composer/installed.json'),
    true,
    flags: JSON_THROW_ON_ERROR
);
$versions = [];
foreach ($installed['packages'] ?? $installed as $package) {
    $versions[$package['name']] = $package['version'];
}
ksort($versions);

$caseFiles = glob($casesDir . '/*.json') ?: [];
sort($caseFiles);

foreach ($caseFiles as $file) {
    $group = basename($file, '.json');
    $cases = json_decode((string) file_get_contents($file), true, flags: JSON_THROW_ON_ERROR);
    $out = [];
    foreach ($cases['cases'] as $case) {
        $out[] = ['id' => $case['id'], 'out' => dispatch($case)];
    }
    $fixture = [
        'generated_by' => [
            'generator' => 'conformance/php/generate.php',
            'php' => PHP_VERSION,
            'packages' => $versions,
        ],
        'group' => $group,
        'cases' => $out,
    ];
    file_put_contents(
        "$outDir/$group.json",
        json_encode($fixture, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE) . "\n"
    );
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function dispatch(array $case): array
{
    $op = (string) $case['op'];

    return match ($op) {
        'myers_calculate' => runMyersCalculate($case),
        'diff_to_array' => runDiffToArray($case),
        'strict_unified' => runStrictUnified($case),
        'strict_unified_reuse' => runStrictUnifiedReuse($case),
        'strict_unified_empty_entries' => runStrictUnifiedEmptyEntries($case),
        'strict_unified_config_error' => runStrictUnifiedConfigError($case),
        'diff_only' => runDiffOnly($case),
        'parser_parse' => runParserParse($case),
        default => throw new RuntimeException("Unknown op: {$op}"),
    };
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function runMyersCalculate(array $case): array
{
    /** @var list<string> $from */
    $from = $case['from'];
    /** @var list<string> $to */
    $to = $case['to'];

    $entries = (new MyersDiff())->calculate($from, $to);

    return ['entries' => $entries];
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function runDiffToArray(array $case): array
{
    $differ = new Differ(new DiffOnlyOutputBuilder(''));
    /** @var array<int|string, int|string>|string $from */
    $from = $case['from'];
    /** @var array<int|string, int|string>|string $to */
    $to = $case['to'];

    return ['entries' => $differ->diffToArray($from, $to)];
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function runStrictUnified(array $case): array
{
    /** @var array<string, mixed> $options */
    $options = $case['options'] ?? [];
    $differ = new Differ(new StrictUnifiedDiffOutputBuilder($options));
    /** @var array<int|string, int|string>|string $from */
    $from = $case['from'];
    /** @var array<int|string, int|string>|string $to */
    $to = $case['to'];

    return ['diff' => $differ->diff($from, $to)];
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function runStrictUnifiedReuse(array $case): array
{
    /** @var array<string, mixed> $options */
    $options = $case['options'] ?? [];
    $differ = new Differ(new StrictUnifiedDiffOutputBuilder($options));
    $results = [];
    /** @var list<array{from: string|list<string>, to: string|list<string>}> $calls */
    $calls = $case['calls'];
    foreach ($calls as $call) {
        $results[] = $differ->diff($call['from'], $call['to']);
    }

    return ['diffs' => $results];
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function runStrictUnifiedEmptyEntries(array $case): array
{
    /** @var array<string, mixed> $options */
    $options = $case['options'] ?? [];
    $builder = new StrictUnifiedDiffOutputBuilder($options);

    return ['diff' => $builder->getDiff([])];
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function runStrictUnifiedConfigError(array $case): array
{
    /** @var array<string, mixed> $options */
    $options = $case['options'] ?? [];
    try {
        new StrictUnifiedDiffOutputBuilder($options);

        return ['error' => false, 'message' => null];
    } catch (ConfigurationException $e) {
        return ['error' => true, 'message' => $e->getMessage()];
    }
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function runDiffOnly(array $case): array
{
    $builder = array_key_exists('header', $case)
        ? new DiffOnlyOutputBuilder((string) $case['header'])
        : new DiffOnlyOutputBuilder();
    $differ = new Differ($builder);
    /** @var array<int|string, int|string>|string $from */
    $from = $case['from'];
    /** @var array<int|string, int|string>|string $to */
    $to = $case['to'];

    return ['diff' => $differ->diff($from, $to)];
}

/**
 * @param array<string, mixed> $case
 * @return array<string, mixed>
 */
function runParserParse(array $case): array
{
    $parser = new Parser();
    $diffs = $parser->parse((string) $case['input']);

    $serialized = [];
    foreach ($diffs as $diff) {
        $chunks = [];
        foreach ($diff->chunks() as $chunk) {
            $lines = [];
            foreach ($chunk->lines() as $line) {
                $lines[] = [
                    'type' => $line->type(),
                    'content' => $line->content(),
                ];
            }
            $chunks[] = [
                'start' => $chunk->start(),
                'startRange' => $chunk->startRange(),
                'end' => $chunk->end(),
                'endRange' => $chunk->endRange(),
                'lines' => $lines,
            ];
        }
        $serialized[] = [
            'from' => $diff->from(),
            'to' => $diff->to(),
            'chunks' => $chunks,
        ];
    }

    return ['diffs' => $serialized];
}
