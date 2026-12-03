#!/usr/bin/env python3
"""Route isolated chapter reviews and validate partial reports; no repository execution.

Chapter numbering (v1.2): the kubebuilder track leads (chapters 1-8), the
security/supplement track follows (chapters 9-16).
  ch1-8   -> references/kb/ch01.md .. ch08.md   (K01-* .. K08-*)
  ch9-16  -> references/ch01.md .. ch08.md      (S01-* .. S08-*, plus E-* extended)
Reference files keep their on-disk names; only the chapter-number mapping changed.
"""
import argparse
import json
from pathlib import Path
import re

import validate_report as report

ROOT = Path(__file__).resolve().parents[1]

# Kubebuilder track leads: chapters 1-8 -> kb/ch01..ch08 (K01..K08). No extended checks.
KB_CHAPTERS = range(1, 9)

# Security track follows: chapters 9-16 -> ch01..ch08 (S01..S08) plus assigned E-* checks.
# Key is the overall chapter number; value is (security file index, extended checks).
SECURITY = {
    9:  (1, ('E-01', 'E-02', 'E-03')),
    10: (2, ('E-04',)),
    11: (3, ('E-05', 'E-06')),
    12: (4, ('E-07',)),
    13: (5, ('E-08', 'E-09')),
    14: (6, ('E-10',)),
    15: (7, ('E-11',)),
    16: (8, ()),
}


def _kb_index(chapter):
    """1-based kb file index for an overall chapter in 1-8."""
    return chapter


def _sec_index(chapter):
    """1-based security file index for an overall chapter in 9-16."""
    return SECURITY[chapter][0]


def check_ids(chapter, root=ROOT):
    track = 'design' if chapter in KB_CHAPTERS else 'security'
    all_ids = report.catalog(root, track)
    if chapter in KB_CHAPTERS:
        prefix = 'K%02d-' % _kb_index(chapter)
        return [key for key in all_ids if key.startswith(prefix)]
    elif chapter in SECURITY:
        sec_n, extended = SECURITY[chapter]
        prefix = 'S%02d-' % sec_n
        extended = list(extended)
        if not set(extended) <= set(all_ids):
            raise ValueError('chapter mapping references missing extended checks')
        return [key for key in all_ids if key.startswith(prefix)] + extended
    else:
        raise ValueError('chapter must be between 1 and 16')


def plan(root=ROOT, track=None):
    catalog = report.catalog(root, track)
    selected = report.selected_tracks(root, track)
    chapters = []
    tracks = {}
    if 'design' in selected:
        tracks['kubebuilder'] = {'chapters': list(KB_CHAPTERS), 'synthesis': None}
        for n in KB_CHAPTERS:
            chapters.append({'chapter': n, 'reference': 'references/kb/ch%02d.md' % _kb_index(n),
                             'track': 'kubebuilder', 'check_ids': check_ids(n, root)})
    if 'security' in selected:
        tracks['security'] = {'chapters': list(SECURITY), 'synthesis': 16}
        for n in SECURITY:
            chapters.append({'chapter': n, 'reference': 'references/ch%02d.md' % _sec_index(n),
                             'track': 'security', 'check_ids': check_ids(n, root)})
    owned = [key for ch in chapters for key in ch['check_ids']]
    if len(owned) != len(set(owned)) or set(owned) != set(catalog):
        raise ValueError('chapter assignment must cover the catalog exactly once')
    return {
        'chapters': chapters,
        'tracks': tracks,
        'default_order': [ch['chapter'] for ch in chapters],
        'parallel_after': 1 if 'design' in selected else 9,
    }


def context(chapter, root=ROOT):
    ids = check_ids(chapter, root)
    refs = Path(root) / 'references'
    if chapter in KB_CHAPTERS:
        chapter_text = (refs / 'kb' / ('ch%02d.md' % _kb_index(chapter))).read_text(encoding='utf-8')
        supplement = ''
    else:
        chapter_text = (refs / ('ch%02d.md' % _sec_index(chapter))).read_text(encoding='utf-8')
        extended_text = (refs / 'extended-checks.md').read_text(encoding='utf-8')
        sections = re.split(r'(?m)(?=^## E-\d{2}\b)', extended_text)
        selected = [s for s in sections[1:]
                    if report.ID.findall(s) and report.ID.findall(s)[0] in ids]
        supplement = '\n\n' + sections[0] + '\n'.join(selected) if selected else ''
    header = ('Assigned chapter: %02d\nAssigned check IDs: %s\n'
              'This is one chapter context, not a full audit. Follow chapter-workflow.md.\n\n'
              % (chapter, ', '.join(ids)))
    return header + chapter_text + supplement


def validate(doc, chapter, root=ROOT):
    errors = report.validate(doc, check_ids(chapter, root))
    scope = doc.get('scope') if isinstance(doc, dict) else None
    if not isinstance(scope, dict) or scope.get('mode') != 'targeted':
        errors.append('chapter report requires scope.mode=targeted')
    if not isinstance(scope, dict) or type(scope.get('chapter')) is not int or scope['chapter'] != chapter:
        errors.append('scope.chapter must match the requested chapter')
    return errors


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest='command', required=True)
    plan_command = commands.add_parser('plan', help='List chapter ownership without loading rule text')
    plan_command.add_argument('--track', choices=('design', 'security', 'all'),
                              help='Plan only this skill; default is all installed tracks')
    for name in ('context', 'validate'):
        command = commands.add_parser(name)
        command.add_argument('chapter', type=int, choices=range(1, 17))
        if name == 'validate':
            command.add_argument('report')
    args = parser.parse_args()
    try:
        if args.command == 'plan':
            print(json.dumps(plan(track=args.track), indent=2))
        elif args.command == 'context':
            print(context(args.chapter))
        else:
            doc = json.loads(Path(args.report).read_text(encoding='utf-8'))
            errors = validate(doc, args.chapter)
            print(json.dumps({'valid': not errors, 'chapter': args.chapter,
                              'chapter_checks': len(check_ids(args.chapter)), 'errors': errors,
                              'meaning': 'Partial report structure only; not a full audit or proof of context isolation'},
                             indent=2))
            return 1 if errors else 0
    except (OSError, ValueError, TypeError) as error:
        print(json.dumps({'valid': False, 'errors': [str(error)]}))
        return 2
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
