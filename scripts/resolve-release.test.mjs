import test from 'node:test'
import assert from 'node:assert/strict'
import { buildReleaseNotes, resolveRelease } from './resolve-release.mjs'

test('push to main auto-increments patch version from highest semver tag', () => {
  const res = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v0.1.0', 'v0.1.2', 'v0.1.10', 'v0.1.9'],
    headTags: [],
    commitMessage: 'feat: improve updater progress display',
    wailsVersion: '0.1.0',
    now: new Date('2026-12-29T08:00:00.000Z'),
  })
  assert.equal(res.shouldRelease, true)
  assert.equal(res.version, '0.1.11')
  assert.equal(res.tag, 'v0.1.11')
  assert.equal(res.prevTag, 'v0.1.10')
  assert.equal(res.buildDate, '2026-12-29T08:00:00Z')
})

test('push to main uses wails.json version when explicitly bumped higher than latest tag', () => {
  const res = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v0.1.2'],
    headTags: [],
    commitMessage: 'chore: bump version to 0.2.0',
    wailsVersion: '0.2.0',
  })
  assert.equal(res.shouldRelease, true)
  assert.equal(res.version, '0.2.0')
  assert.equal(res.tag, 'v0.2.0')
  assert.equal(res.prevTag, 'v0.1.2')
})

test('push to main respects [minor] and [major] markers', () => {
  const minor = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v0.1.2'],
    commitMessage: 'feat: new feature [minor]',
  })
  assert.equal(minor.tag, 'v0.2.0')

  const major = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v0.2.5'],
    commitMessage: 'feat!: breaking release [major]',
  })
  assert.equal(major.tag, 'v1.0.0')
})

test('push to main skips when commit requests [skip release] or HEAD is already tagged', () => {
  const skipped = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v0.1.2'],
    commitMessage: 'docs: typo fix [skip release]',
  })
  assert.equal(skipped.shouldRelease, false)

  const tagged = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v0.1.2'],
    headTags: ['v0.1.2'],
    commitMessage: 'release v0.1.2',
  })
  assert.equal(tagged.shouldRelease, false)
})

test('tag push and manual workflow_dispatch honor explicit version', () => {
  const tagPush = resolveRelease({
    eventName: 'push',
    ref: 'refs/tags/v0.3.0',
    refName: 'v0.3.0',
    tags: ['v0.1.2', 'v0.3.0'],
  })
  assert.equal(tagPush.shouldRelease, true)
  assert.equal(tagPush.tag, 'v0.3.0')
  assert.equal(tagPush.prevTag, 'v0.1.2')

  const dispatch = resolveRelease({
    eventName: 'workflow_dispatch',
    inputVersion: '0.4.0',
    tags: ['v0.3.0'],
  })
  assert.equal(dispatch.shouldRelease, true)
  assert.equal(dispatch.tag, 'v0.4.0')
  assert.equal(dispatch.prevTag, 'v0.3.0')
})

test('buildReleaseNotes prefers CHANGELOG section and falls back to commit log', () => {
  const fromChangelog = buildReleaseNotes({
    tag: 'v0.1.2',
    prevTag: 'v0.1.1',
    changelogText: '# 更新日志\n\n## v0.1.2\n\n### 修复\n- 修复更新逻辑\n\n## v0.1.1\n- 旧内容\n',
    commits: ['- ignored commit (abc1234)'],
  })
  assert.match(fromChangelog, /修复更新逻辑/)
  assert.doesNotMatch(fromChangelog, /旧内容/)
  assert.doesNotMatch(fromChangelog, /ignored commit/)

  const fromCommits = buildReleaseNotes({
    tag: 'v0.1.3',
    prevTag: 'v0.1.2',
    changelogText: '# 更新日志\n\n## v0.1.2\n- 旧内容\n',
    commits: ['- feat: 自动构建与更新进度 (1234567)'],
  })
  assert.match(fromCommits, /自 v0\.1\.2 以来的提交/)
  assert.match(fromCommits, /自动构建与更新进度/)
})

test('rejects invalid semver inputs including bare v, double v, and leading zeros', () => {
  for (const bad of ['v', 'vv1.2.3', '01.2.3', 'v0.01.2', 'v1.2.3-rc1']) {
    assert.throws(
      () =>
        resolveRelease({
          eventName: 'workflow_dispatch',
          inputVersion: bad,
          tags: ['v0.1.2'],
        }),
      /Invalid release version/,
    )
  }
})

test('rejects explicit version reusing tag on a different commit and allows same commit', () => {
  assert.throws(
    () =>
      resolveRelease({
        eventName: 'workflow_dispatch',
        inputVersion: 'v0.1.2',
        tags: ['v0.1.2'],
        headSha: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
        tagCommits: { 'v0.1.2': 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb' },
      }),
    /does not match HEAD/,
  )

  const sameCommit = resolveRelease({
    eventName: 'workflow_dispatch',
    inputVersion: 'v0.1.2',
    tags: ['v0.1.2'],
    headSha: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
    tagCommits: { 'v0.1.2': 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' },
  })
  assert.equal(sameCommit.shouldRelease, true)
  assert.equal(sameCommit.tag, 'v0.1.2')
})

test('sets makeLatest=false when backporting older version and uses mergedTags for notesPrevTag', () => {
  const backport = resolveRelease({
    eventName: 'workflow_dispatch',
    inputVersion: 'v0.2.1',
    tags: ['v0.2.0', 'v0.3.0'],
    mergedTags: ['v0.2.0'],
  })
  assert.equal(backport.makeLatest, false)
  assert.equal(backport.prevTag, 'v0.2.0')
  assert.equal(backport.notesPrevTag, 'v0.2.0')

  const mainPush = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v1.5.0', 'v1.5.1'],
    mergedTags: ['v1.5.0'],
    commitMessage: 'feat: main update',
  })
  assert.equal(mainPush.tag, 'v1.5.2')
  assert.equal(mainPush.prevTag, 'v1.5.0')
  assert.equal(mainPush.notesPrevTag, 'v1.5.0')
  assert.equal(mainPush.makeLatest, true)

  // Unmerged higher tag on a side branch must not bump main into 1.6.x or overwrite latest.
  const mainWithHigherSideBranch = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v1.5.1', 'v1.6.0'],
    mergedTags: ['v1.5.1'],
    commitMessage: 'fix: hotfix on main',
  })
  assert.equal(mainWithHigherSideBranch.tag, 'v1.5.2')
  assert.equal(mainWithHigherSideBranch.prevTag, 'v1.5.1')
  assert.equal(mainWithHigherSideBranch.notesPrevTag, 'v1.5.1')
  assert.equal(mainWithHigherSideBranch.makeLatest, false)
})

test('safely increments version components beyond Number.MAX_SAFE_INTEGER using BigInt', () => {
  const res = resolveRelease({
    eventName: 'push',
    ref: 'refs/heads/main',
    refName: 'main',
    tags: ['v1.0.9007199254740992'],
    commitMessage: 'fix: overflow test',
  })
  assert.equal(res.tag, 'v1.0.9007199254740993')
})
