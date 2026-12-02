#!/usr/bin/env python3
"""Read-only file inventory for operator audit scope. Python 3.9+."""
import json
import os
import sys
from pathlib import Path

SKIP_DIRS = {'.git', 'vendor', 'node_modules', '__pycache__', '.cache', 'dist', 'bin', 'testdata'}
SOURCE_EXTS = {'.go', '.py', '.rs', '.java', '.ts', '.js'}
MANIFEST_EXTS = {'.yaml', '.yml', '.json', '.toml'}
WORKFLOW_DIRS = {'.github', '.gitlab', '.circleci', 'Jenkinsfile'}


def scan(root):
    root = Path(root).resolve()
    if not root.is_dir():
        raise ValueError('not a directory: ' + str(root))

    result = {
        'root': str(root),
        'source_files': [],
        'manifest_files': [],
        'workflow_files': [],
        'dockerfile': [],
        'go_mod': None,
        'go_sum': None,
        'crd_dirs': [],
        'rbac_dirs': [],
        'config_dirs': [],
        'test_dirs': [],
        'chart_dirs': [],
        'exclusions': [],
    }

    for dirpath, dirnames, filenames in os.walk(root):
        rel = Path(dirpath).relative_to(root)
        parts = rel.parts

        # Skip vendor/generated dirs
        skip = [d for d in dirnames if d in SKIP_DIRS]
        for d in skip:
            dirnames.remove(d)
            result['exclusions'].append(str(rel / d))

        for fname in filenames:
            fpath = Path(dirpath) / fname
            rel_fpath = str(fpath.relative_to(root))
            ext = fpath.suffix.lower()
            name = fpath.name.lower()

            if ext in SOURCE_EXTS:
                result['source_files'].append(rel_fpath)
            elif ext in MANIFEST_EXTS:
                result['manifest_files'].append(rel_fpath)
                # Classify by path hints
                if 'crd' in rel_fpath or 'crds' in parts:
                    if rel_fpath not in result['crd_dirs']:
                        d = str(Path(dirpath).relative_to(root))
                        if d not in result['crd_dirs']:
                            result['crd_dirs'].append(d)
                if 'rbac' in rel_fpath:
                    d = str(Path(dirpath).relative_to(root))
                    if d not in result['rbac_dirs']:
                        result['rbac_dirs'].append(d)
                if any(p in ('config', 'deploy', 'manifests', 'helm') for p in parts):
                    d = str(Path(dirpath).relative_to(root))
                    if d not in result['config_dirs']:
                        result['config_dirs'].append(d)
                if any(p in ('charts', 'helm') for p in parts):
                    d = str(Path(dirpath).relative_to(root))
                    if d not in result['chart_dirs']:
                        result['chart_dirs'].append(d)
            elif name in ('dockerfile', 'dockerfile.operator', 'dockerfile.manager') or name.startswith('dockerfile.'):
                result['dockerfile'].append(rel_fpath)
            elif name == 'go.mod':
                result['go_mod'] = rel_fpath
            elif name == 'go.sum':
                result['go_sum'] = rel_fpath

            # Workflow files
            if any(str(rel).startswith(wd) for wd in WORKFLOW_DIRS) or name == 'jenkinsfile':
                if rel_fpath not in result['workflow_files']:
                    result['workflow_files'].append(rel_fpath)

        # Test directories
        if any(p in ('test', 'tests', 'e2e', 'integration') for p in parts):
            d = str(rel)
            if d not in result['test_dirs']:
                result['test_dirs'].append(d)

    result['summary'] = {
        'source_count': len(result['source_files']),
        'manifest_count': len(result['manifest_files']),
        'has_go_mod': result['go_mod'] is not None,
        'has_go_sum': result['go_sum'] is not None,
        'has_dockerfile': len(result['dockerfile']) > 0,
        'has_workflows': len(result['workflow_files']) > 0,
        'has_crds': len(result['crd_dirs']) > 0,
        'has_rbac': len(result['rbac_dirs']) > 0,
        'has_helm': len(result['chart_dirs']) > 0,
        'has_tests': len(result['test_dirs']) > 0,
    }

    return result


def main():
    if len(sys.argv) != 2:
        print('usage: inventory.py /path/to/operator', file=sys.stderr)
        return 1
    try:
        result = scan(sys.argv[1])
        print(json.dumps(result, indent=2))
        return 0
    except (OSError, ValueError) as e:
        print(json.dumps({'error': str(e)}))
        return 2


if __name__ == '__main__':
    raise SystemExit(main())
