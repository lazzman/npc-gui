import fs from 'node:fs'
import path from 'node:path'
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const STRICT_SEMVER_RE = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/

export function stripSingleV(value) {
  const trimmed = String(value || '').trim()
  if (/^[vV]/.test(trimmed)) {
    return trimmed.slice(1)
  }
  return trimmed
}

export function parseSemver(value) {
  const raw = stripSingleV(value)
  const match = raw.match(STRICT_SEMVER_RE)
  if (!match) return null
  return [BigInt(match[1]), BigInt(match[2]), BigInt(match[3])]
}

export function compareSemver(a, b) {
  const pa = parseSemver(a)
  const pb = parseSemver(b)
  if (!pa && !pb) return 0
  if (!pa) return -1
  if (!pb) return 1
  for (let i = 0; i < 3; i++) {
    if (pa[i] !== pb[i]) return pa[i] < pb[i] ? -1 : 1
  }
  return 0
}

export function formatSemver(parts) {
  return `${parts[0].toString()}.${parts[1].toString()}.${parts[2].toString()}`
}

export function sortTagsDescending(tags) {
  return [...tags]
    .map((tag) => String(tag || '').trim())
    .filter((tag) => parseSemver(tag) !== null)
    .sort((a, b) => compareSemver(b, a))
}

function assertTagMatchesCommit(tag, tagCommits, headSha) {
  if (!tagCommits || !headSha) return
  const existingSha = tagCommits[tag]
  if (existingSha && existingSha !== headSha) {
    throw new Error(
      `Tag "${tag}" already points to commit ${existingSha}, which does not match HEAD (${headSha})`,
    )
  }
}

export function resolveRelease({
  eventName = '',
  ref = '',
  refName = '',
  inputVersion = '',
  tags = [],
  mergedTags,
  headTags = [],
  headSha = '',
  tagCommits = {},
  commitMessage = '',
  wailsVersion = '',
  now = new Date(),
}) {
  const sortedTags = sortTagsDescending(tags)
  const sortedMerged = sortTagsDescending(
    Array.isArray(mergedTags) ? mergedTags : tags,
  )
  const allTagSet = new Set(sortedTags.map((tag) => 'v' + stripSingleV(tag)))
  const globalLatestTag = sortedTags[0] ? 'v' + stripSingleV(sortedTags[0]) : ''
  const branchLatestTag = sortedMerged[0] ? 'v' + stripSingleV(sortedMerged[0]) : ''
  const buildDate = now.toISOString().replace(/\.\d{3}Z$/, 'Z')

  const findPrev = (list, targetVersion) => {
    const prev = list.find((item) => compareSemver(item, targetVersion) < 0)
    return prev ? 'v' + stripSingleV(prev) : ''
  }

  const trimmedInput = String(inputVersion || '').trim()
  if (eventName === 'workflow_dispatch' && trimmedInput !== '') {
    const parsed = parseSemver(trimmedInput)
    if (!parsed) {
      throw new Error(
        `Invalid release version "${inputVersion}"; expected strict SemVer X.Y.Z or vX.Y.Z`,
      )
    }
    const version = formatSemver(parsed)
    const tag = 'v' + version
    assertTagMatchesCommit(tag, tagCommits, headSha)
    const makeLatest = !globalLatestTag || compareSemver(version, globalLatestTag) >= 0
    return {
      shouldRelease: true,
      version,
      tag,
      prevTag: findPrev(sortedTags, version),
      notesPrevTag: findPrev(sortedMerged, version),
      makeLatest,
      buildDate,
      skipReason: '',
    }
  }

  if (ref.startsWith('refs/tags/v')) {
    const rawTag = String(refName || ref.slice('refs/tags/'.length)).trim()
    const parsed = parseSemver(rawTag)
    if (!parsed) {
      throw new Error(
        `Tag "${rawTag}" is not a valid strict SemVer vX.Y.Z tag`,
      )
    }
    const version = formatSemver(parsed)
    const tag = 'v' + version
    assertTagMatchesCommit(tag, tagCommits, headSha)
    const makeLatest = !globalLatestTag || compareSemver(version, globalLatestTag) >= 0
    return {
      shouldRelease: true,
      version,
      tag,
      prevTag: findPrev(sortedTags, version),
      notesPrevTag: findPrev(sortedMerged, version),
      makeLatest,
      buildDate,
      skipReason: '',
    }
  }

  if (eventName === 'push') {
    if (/\[(skip release|no release|release skip)\]/i.test(commitMessage)) {
      return {
        shouldRelease: false,
        version: '',
        tag: '',
        prevTag: branchLatestTag,
        notesPrevTag: branchLatestTag,
        makeLatest: false,
        buildDate,
        skipReason: 'Commit message contains [skip release]',
      }
    }
    const existingHeadTag = sortTagsDescending(headTags)[0]
    if (existingHeadTag) {
      return {
        shouldRelease: false,
        version: '',
        tag: '',
        prevTag: branchLatestTag,
        notesPrevTag: branchLatestTag,
        makeLatest: false,
        buildDate,
        skipReason: `HEAD is already tagged with ${existingHeadTag}`,
      }
    }
  }

  const wailsParsed = parseSemver(wailsVersion)
  let nextParts
  if (wailsParsed && (!branchLatestTag || compareSemver(formatSemver(wailsParsed), branchLatestTag) > 0)) {
    nextParts = [...wailsParsed]
  } else if (branchLatestTag) {
    const base = parseSemver(branchLatestTag)
    if (/\[major\]/i.test(commitMessage)) {
      nextParts = [base[0] + 1n, 0n, 0n]
    } else if (/\[minor\]/i.test(commitMessage)) {
      nextParts = [base[0], base[1] + 1n, 0n]
    } else {
      nextParts = [base[0], base[1], base[2] + 1n]
    }
  } else {
    nextParts = [0n, 1n, 0n]
  }

  while (allTagSet.has('v' + formatSemver(nextParts))) {
    nextParts[2] += 1n
  }

  const version = formatSemver(nextParts)
  const makeLatest = !globalLatestTag || compareSemver(version, globalLatestTag) >= 0
  return {
    shouldRelease: true,
    version,
    tag: 'v' + version,
    prevTag: branchLatestTag,
    notesPrevTag: findPrev(sortedMerged, version),
    makeLatest,
    buildDate,
    skipReason: '',
  }
}

export function extractChangelogSection(changelogText, tag) {
  const heading = `## ${tag}`
  const lines = String(changelogText || '').split(/\r?\n/)
  const out = []
  let found = false
  for (const line of lines) {
    if (!found) {
      if (line.trim() === heading) {
        found = true
      }
      continue
    }
    if (/^##\s+/.test(line)) {
      break
    }
    out.push(line)
  }
  return out.join('\n').trim()
}

export function buildReleaseNotes({ tag, prevTag = '', changelogText = '', commits = [] }) {
  const header = [
    '### 安装与更新',
    '- 已安装用户可直接在应用内「设置 → 客户端更新」一键检查并更新。',
    '- macOS: 下载对应架构的 `npc-gui_..._darwin_<arch>.app.zip`，解压后拖入「应用程序」。',
    '- Windows: 下载 `npc-gui_..._windows_amd64_installer.exe` 安装，或使用 `npc-gui_..._windows_amd64.exe` 便携版。',
    '- Linux: 下载 `npc-gui_..._linux_amd64.tar.gz`，解压后运行 `npc-gui`。',
  ].join('\n')

  const changelogSection = extractChangelogSection(changelogText, tag)
  if (changelogSection) {
    return `${header}\n\n${changelogSection}\n`
  }

  const cleanCommits = commits
    .map((line) => String(line || '').trim())
    .filter(Boolean)

  if (cleanCommits.length > 0) {
    const rangeHint = prevTag ? `自 ${prevTag} 以来的提交` : '本次发布提交'
    return `${header}\n\n### 更新内容（${rangeHint}）\n${cleanCommits.join('\n')}\n`
  }

  return `${header}\n\n### 更新内容\n- 例行自动构建与版本发布。\n`
}

function git(args, cwd) {
  try {
    return execFileSync('git', args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim()
  } catch {
    return ''
  }
}

function readTagCommits(tags, cwd) {
  const map = {}
  for (const tag of tags) {
    const sha = git(['rev-parse', `${tag}^{commit}`], cwd)
    if (sha) {
      map[tag] = sha
    }
  }
  return map
}

function readWailsVersion(root) {
  try {
    const raw = fs.readFileSync(path.join(root, 'wails.json'), 'utf8')
    const parsed = JSON.parse(raw)
    return String(parsed?.info?.productVersion || '')
  } catch {
    return ''
  }
}

function appendGithubOutput(filePath, entries) {
  if (!filePath) return
  const lines = Object.entries(entries).map(([key, value]) => `${key}=${String(value ?? '')}`)
  fs.appendFileSync(filePath, lines.join('\n') + '\n')
}

function runCli() {
  const root = process.cwd()
  const args = process.argv.slice(2)

  if (args.includes('--notes')) {
    const tag = process.env.TAG || ''
    const prevTag = process.env.NOTES_PREV_TAG || process.env.PREV_TAG || ''
    const outPath = process.env.NOTES_OUT || 'release-notes.md'
    let changelogText = ''
    try {
      changelogText = fs.readFileSync(path.join(root, 'CHANGELOG.md'), 'utf8')
    } catch {
      changelogText = ''
    }
    const logArgs = prevTag
      ? ['log', `${prevTag}..HEAD`, '--first-parent', '--pretty=format:- %s (%h)']
      : ['log', '-n', '20', '--first-parent', '--pretty=format:- %s (%h)']
    const rawCommits = git(logArgs, root)
    const commits = rawCommits ? rawCommits.split(/\r?\n/) : []
    const notes = buildReleaseNotes({ tag, prevTag, changelogText, commits })
    fs.writeFileSync(path.resolve(root, outPath), notes, 'utf8')
    process.stdout.write(notes)
    return
  }

  const tags = git(['tag', '-l', 'v*'], root).split(/\r?\n/).filter(Boolean)
  const mergedTags = git(['tag', '--merged', 'HEAD', '-l', 'v*'], root).split(/\r?\n/).filter(Boolean)
  const headTags = git(['tag', '--points-at', 'HEAD', 'v*'], root).split(/\r?\n/).filter(Boolean)
  const headSha = git(['rev-parse', 'HEAD'], root)
  const tagCommits = readTagCommits(tags, root)
  const commitMessage = git(['log', '-1', '--pretty=%B'], root)
  const wailsVersion = readWailsVersion(root)

  const resolved = resolveRelease({
    eventName: process.env.GITHUB_EVENT_NAME || '',
    ref: process.env.GITHUB_REF || '',
    refName: process.env.GITHUB_REF_NAME || '',
    inputVersion: process.env.INPUT_VERSION || '',
    tags,
    mergedTags,
    headTags,
    headSha,
    tagCommits,
    commitMessage,
    wailsVersion,
  })

  appendGithubOutput(process.env.GITHUB_OUTPUT, {
    should_release: resolved.shouldRelease ? 'true' : 'false',
    version: resolved.version,
    tag: resolved.tag,
    prev_tag: resolved.prevTag,
    notes_prev_tag: resolved.notesPrevTag,
    make_latest: resolved.makeLatest ? 'true' : 'false',
    build_date: resolved.buildDate,
    skip_reason: resolved.skipReason,
  })

  console.log(JSON.stringify(resolved, null, 2))
}

const thisFile = fileURLToPath(import.meta.url)
if (process.argv[1] && path.resolve(process.argv[1]) === path.resolve(thisFile)) {
  runCli()
}
