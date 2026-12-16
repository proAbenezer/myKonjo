import { useEffect, useMemo, useRef, useState } from 'react'
import { Canvas, useFrame } from '@react-three/fiber'
import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js'
import { VRMLoaderPlugin, VRMUtils, type VRM } from '@pixiv/three-vrm'
import * as THREE from 'three'
import type { Emotion } from './api/chat'

/**
 * Emotion drives facial expression only; it never touches the transcript. This
 * mapping is the whole "controller" described in architecture 10.4, which keeps
 * the renderer independent of the conversation code.
 *
 * VRM standard expressions are happy, angry, sad, relaxed, surprised, and the
 * visemes. Everything maps into those, so a model that only implements the
 * standard set still animates.
 */
const EXPRESSION: Record<Emotion, { preset: string; weight: number }> = {
  neutral: { preset: 'relaxed', weight: 0.15 },
  warm: { preset: 'relaxed', weight: 0.7 },
  happy: { preset: 'happy', weight: 0.9 },
  playful: { preset: 'happy', weight: 0.7 },
  shy: { preset: 'relaxed', weight: 0.9 },
  sad: { preset: 'sad', weight: 0.8 },
  concerned: { preset: 'sad', weight: 0.45 },
  angry: { preset: 'angry', weight: 0.7 },
  thinking: { preset: 'relaxed', weight: 0.35 },
}

// Blink is not an emotion; it runs on its own timer so she always looks alive.
const BLINK_INTERVAL = 4.2

type VrmProps = {
  url: string
  emotion: Emotion
  speaking: boolean
  onError: () => void
  onReady: () => void
}

function Vrm({ url, emotion, speaking, onError, onReady }: VrmProps) {
  const vrmRef = useRef<VRM | null>(null)
  const groupRef = useRef<THREE.Group>(null)
  const blinkRef = useRef(0)
  const [loaded, setLoaded] = useState(false)

  useEffect(() => {
    let disposed = false
    const loader = new GLTFLoader()
    loader.register((parser) => new VRMLoaderPlugin(parser))

    loader.load(
      url,
      (gltf) => {
        if (disposed) return
        const vrm = gltf.userData.vrm as VRM | undefined
        if (!vrm) {
          onError()
          return
        }

        // VRM 0.x models face away from the camera; rotate to match VRM 1.0.
        VRMUtils.rotateVRM0(vrm)
        // Drop helper nodes and merge skeletons: a measurable GPU win.
        VRMUtils.removeUnnecessaryVertices(gltf.scene)
        VRMUtils.combineSkeletons(gltf.scene)

        vrm.scene.traverse((obj) => {
          obj.frustumCulled = false
        })

        vrmRef.current = vrm
        groupRef.current?.add(vrm.scene)
        setLoaded(true)
        onReady()
      },
      undefined,
      () => {
        if (!disposed) onError()
      },
    )

    return () => {
      disposed = true
      const vrm = vrmRef.current
      if (vrm) {
        VRMUtils.deepDispose(vrm.scene)
        groupRef.current?.remove(vrm.scene)
        vrmRef.current = null
      }
    }
  }, [url, onError, onReady])

  // Ease the expression toward the target instead of snapping, so a new reply
  // does not make her face jump.
  useFrame((_, delta) => {
    const vrm = vrmRef.current
    if (!vrm?.expressionManager) return

    const target = EXPRESSION[emotion] ?? EXPRESSION.neutral
    const step = Math.min(1, delta * 5)

    for (const preset of ['happy', 'relaxed', 'sad', 'angry', 'surprised']) {
      const current = vrm.expressionManager.getValue(preset) ?? 0
      const wanted = preset === target.preset ? target.weight : 0
      vrm.expressionManager.setValue(preset, current + (wanted - current) * step)
    }

    // Blink on a slow cycle; skip while she is mid-expression change.
    blinkRef.current += delta
    if (blinkRef.current > BLINK_INTERVAL) {
      blinkRef.current = 0
    }
    const phase = blinkRef.current
    const blinking = phase > 0.12 ? 0 : 1 - phase / 0.12
    vrm.expressionManager.setValue('blink', blinking)

    // Idle sway, and a little more motion while a reply is streaming.
    if (groupRef.current) {
      const t = performance.now() / 1000
      const amount = speaking ? 0.022 : 0.009
      groupRef.current.rotation.z = Math.sin(t * 0.9) * amount
      groupRef.current.position.y = Math.sin(t * 1.4) * 0.008
    }

    vrm.update(delta)
  })

  return <group ref={groupRef} visible={loaded} />
}

/** Camera framing: head and shoulders, which reads best in a chat column. */
function Rig() {
  useFrame(({ camera }) => {
    camera.lookAt(0, 1.25, 0)
  })
  return null
}

type AvatarProps = {
  emotion: Emotion
  speaking: boolean
}

const MODEL_URL = '/models/konjo.vrm'

export default function Avatar3D({ emotion, speaking }: AvatarProps) {
  const [failed, setFailed] = useState(false)
  const [ready, setReady] = useState(false)

  // Stable callbacks: the loader effect keys on them, and inline arrows would
  // reload the model on every render.
  const handleError = useMemo(() => () => setFailed(true), [])
  const handleReady = useMemo(() => () => setReady(true), [])

  if (failed) {
    return (
      <div className="avatar-missing">
        <div className="avatar-silhouette" aria-hidden="true">
          K
        </div>
        <div className="avatar-missing-text">
          <strong>No avatar model yet</strong>
          <span>
            Add a VRM at <code>frontend/public{MODEL_URL}</code> — emotion is still
            tracked (<em>{emotion}</em>).
          </span>
        </div>
      </div>
    )
  }

  return (
    <div className={speaking ? 'avatar-stage speaking' : 'avatar-stage'}>
      <Canvas
        camera={{ position: [0, 1.35, 1.15], fov: 30 }}
        dpr={[1, 2]}
        gl={{ antialias: true, alpha: true }}
        style={{ background: 'transparent' }}
      >
        <ambientLight intensity={1.1} />
        <directionalLight position={[1, 2, 2]} intensity={1.4} />
        <directionalLight position={[-2, 1, -1]} intensity={0.5} />
        <Rig />
        <Vrm
          url={MODEL_URL}
          emotion={emotion}
          speaking={speaking}
          onError={handleError}
          onReady={handleReady}
        />
      </Canvas>

      {!ready && (
        <div className="avatar-loading" aria-hidden="true">
          <span className="avatar-silhouette">K</span>
        </div>
      )}
    </div>
  )
}
