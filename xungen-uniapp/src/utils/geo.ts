import type { GeoPoint } from '@/types/ancestor'

export const EARTH_RADIUS = 6378137

export const toRadians = (degrees: number) => (degrees * Math.PI) / 180

export const toDegrees = (radians: number) => (radians * 180) / Math.PI

export const normalizeDegrees = (degrees: number) => ((degrees % 360) + 360) % 360

/** 将角度规范化到 (-180, 180] 区间，负值偏左、正值偏右 */
export const toSignedDegrees = (degrees: number) => {
  const normalized = normalizeDegrees(degrees)
  return normalized > 180 ? normalized - 360 : normalized
}

/** 避免罗盘跨 0°/360° 时 CSS 旋转反向绕一整圈 */
export const unwrapAngle = (previous: number, nextNormalized: number) => {
  const prevMod = normalizeDegrees(previous)
  let delta = nextNormalized - prevMod
  if (delta > 180) {
    delta -= 360
  } else if (delta < -180) {
    delta += 360
  }
  return previous + delta
}

export const calculateDistance = (from: GeoPoint, to: GeoPoint) => {
  const phi1 = toRadians(from.latitude)
  const phi2 = toRadians(to.latitude)
  const deltaPhi = toRadians(to.latitude - from.latitude)
  const deltaLambda = toRadians(to.longitude - from.longitude)

  const a =
    Math.sin(deltaPhi / 2) ** 2 +
    Math.cos(phi1) * Math.cos(phi2) * Math.sin(deltaLambda / 2) ** 2

  const distance = 2 * EARTH_RADIUS * Math.asin(Math.min(1, Math.sqrt(a)))
  return Math.round(distance)
}

export const calculateAzimuth = (from: GeoPoint, to: GeoPoint) => {
  const phi1 = toRadians(from.latitude)
  const phi2 = toRadians(to.latitude)
  const deltaLambda = toRadians(to.longitude - from.longitude)

  const y = Math.sin(deltaLambda) * Math.cos(phi2)
  const x =
    Math.cos(phi1) * Math.sin(phi2) -
    Math.sin(phi1) * Math.cos(phi2) * Math.cos(deltaLambda)

  return normalizeDegrees(toDegrees(Math.atan2(y, x)))
}

export const calculateRelativeRotation = (targetAngle: number, heading: number) =>
  normalizeDegrees(targetAngle - heading)

export const formatDistance = (meters?: number) => {
  if (meters === undefined || Number.isNaN(meters)) {
    return '--'
  }
  if (meters < 1000) {
    return `${Math.max(0, Math.round(meters))} 米`
  }
  return `${(meters / 1000).toFixed(2)} 公里`
}

export const getCompassCardinal = (heading: number) => {
  const directions = ['正北', '东北', '正东', '东南', '正南', '西南', '正西', '西北']
  const index = Math.round(normalizeDegrees(heading) / 45) % 8
  return directions[index]
}

export interface DirectionGuidance {
  direction: string
  hint: string
  aligned: boolean
  arrived: boolean
}

export const getDirectionGuidance = (
  relativeRotation: number,
  distance?: number,
): DirectionGuidance => {
  if (distance !== undefined && !Number.isNaN(distance) && distance <= 10) {
    return {
      direction: '已到达附近',
      hint: '墓地就在身边 10 米内，可对照实景照片仔细辨认',
      aligned: true,
      arrived: true,
    }
  }

  const signed = toSignedDegrees(relativeRotation)
  const absDeg = Math.round(Math.abs(signed))

  if (absDeg <= 18) {
    return {
      direction: '正前方',
      hint:
        distance !== undefined && distance <= 30
          ? '方向已对准，沿当前方向慢行即可'
          : '方向已对准，请沿手机正前方直行',
      aligned: true,
      arrived: false,
    }
  }
  if (absDeg >= 158) {
    return {
      direction: '正后方',
      hint: '墓地在您身后，请缓缓转身掉头',
      aligned: false,
      arrived: false,
    }
  }
  if (signed > 0) {
    if (absDeg <= 65) {
      return {
        direction: '右前方',
        hint: `向右微转约 ${absDeg}° 后前行`,
        aligned: false,
        arrived: false,
      }
    }
    if (absDeg <= 115) {
      return {
        direction: '正右侧',
        hint: `向右转身约 ${absDeg}° 面对墓地方向`,
        aligned: false,
        arrived: false,
      }
    }
    return {
      direction: '右后方',
      hint: `向右后方转身约 ${absDeg}°`,
      aligned: false,
      arrived: false,
    }
  }

  if (absDeg <= 65) {
    return {
      direction: '左前方',
      hint: `向左微转约 ${absDeg}° 后前行`,
      aligned: false,
      arrived: false,
    }
  }
  if (absDeg <= 115) {
    return {
      direction: '正左侧',
      hint: `向左转身约 ${absDeg}° 面对墓地方向`,
      aligned: false,
      arrived: false,
    }
  }
  return {
    direction: '左后方',
    hint: `向左后方转身约 ${absDeg}°`,
    aligned: false,
    arrived: false,
  }
}

export const getAccuracyLabel = (accuracy?: number) => {
  if (!accuracy || !Number.isFinite(accuracy)) {
    return '已定位'
  }
  const rounded = Math.round(accuracy)
  if (rounded <= 15) {
    return `定位很准 · 误差约 ${rounded} 米`
  }
  if (rounded <= 40) {
    return `定位良好 · 误差约 ${rounded} 米`
  }
  return `误差约 ${rounded} 米 · 建议地图微调`
}

const roundCoordinate = (value: number, precision = 7) => Number(value.toFixed(precision))

const isValidPoint = (point: GeoPoint) =>
  Number.isFinite(point.latitude) &&
  Number.isFinite(point.longitude) &&
  Math.abs(point.latitude) <= 90 &&
  Math.abs(point.longitude) <= 180

const average = (points: GeoPoint[]) => {
  const total = points.reduce(
    (result, point) => {
      result.latitude += point.latitude
      result.longitude += point.longitude
      result.altitude += point.altitude || 0
      result.accuracy += point.accuracy || 0
      return result
    },
    {
      latitude: 0,
      longitude: 0,
      altitude: 0,
      accuracy: 0,
    },
  )

  const count = points.length || 1
  return {
    latitude: roundCoordinate(total.latitude / count),
    longitude: roundCoordinate(total.longitude / count),
    altitude: total.altitude ? Number((total.altitude / count).toFixed(2)) : undefined,
    accuracy: total.accuracy ? Number((total.accuracy / count).toFixed(2)) : undefined,
    timestamp: Date.now(),
  }
}

const weightedAverage = (points: GeoPoint[]) => {
  const validPoints = points.filter(isValidPoint)
  if (!validPoints.length) {
    return average([])
  }

  let totalWeight = 0
  const total = validPoints.reduce(
    (result, point) => {
      const accuracy = point.accuracy && point.accuracy > 0 ? point.accuracy : 80
      const weight = 1 / Math.max(accuracy, 5)
      totalWeight += weight
      result.latitude += point.latitude * weight
      result.longitude += point.longitude * weight
      result.altitude += (point.altitude || 0) * weight
      result.accuracy += accuracy * weight
      return result
    },
    {
      latitude: 0,
      longitude: 0,
      altitude: 0,
      accuracy: 0,
    },
  )

  const divisor = totalWeight || 1
  return {
    latitude: roundCoordinate(total.latitude / divisor),
    longitude: roundCoordinate(total.longitude / divisor),
    altitude: total.altitude ? Number((total.altitude / divisor).toFixed(2)) : undefined,
    accuracy: total.accuracy ? Number((total.accuracy / divisor).toFixed(2)) : undefined,
    timestamp: Date.now(),
  }
}

export const averageStableLocation = (points: GeoPoint[]) => {
  const validPoints = points.filter(isValidPoint)
  if (validPoints.length <= 2) {
    return average(validPoints)
  }

  const roughCenter = average(validPoints)
  const distances = validPoints.map((point) => ({
    point,
    distance: calculateDistance(roughCenter, point),
  }))
  const sortedDistances = distances.map((item) => item.distance).sort((a, b) => a - b)
  const medianDistance = sortedDistances[Math.floor(sortedDistances.length / 2)]
  const driftThreshold = Math.max(20, medianDistance * 2.5)
  const stablePoints = distances
    .filter((item) => item.distance <= driftThreshold)
    .sort((a, b) => (a.point.accuracy || 9999) - (b.point.accuracy || 9999))
    .slice(0, Math.max(3, Math.ceil(validPoints.length * 0.8)))
    .map((item) => item.point)

  return weightedAverage(stablePoints.length ? stablePoints : validPoints)
}

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

export const ensureLocationPermission = () =>
  new Promise<void>((resolve, reject) => {
    uni.getSetting({
      success(setting) {
        if (setting.authSetting?.['scope.userLocation']) {
          resolve()
          return
        }

        uni.authorize({
          scope: 'scope.userLocation',
          success() {
            resolve()
          },
          fail() {
            uni.showModal({
              title: '需要定位权限',
              content: '请允许使用位置信息，用于记录墓地坐标和进山寻路。',
              confirmText: '去授权',
              success(modalResult) {
                if (!modalResult.confirm) {
                  reject(new Error('未授权定位权限'))
                  return
                }
                uni.openSetting({
                  success(openResult) {
                    if (openResult.authSetting?.['scope.userLocation']) {
                      resolve()
                    } else {
                      reject(new Error('未授权定位权限'))
                    }
                  },
                  fail: reject,
                })
              },
              fail: reject,
            })
          },
        })
      },
      fail: reject,
    })
  })

const rawGetCurrentLocation = () =>
  new Promise<GeoPoint>((resolve, reject) => {
    uni.getLocation({
      type: 'gcj02',
      altitude: true,
      isHighAccuracy: true,
      highAccuracyExpireTime: 10000,
      timeout: 10000,
      success(result) {
        resolve({
          latitude: result.latitude,
          longitude: result.longitude,
          altitude: result.altitude,
          accuracy: result.accuracy,
          timestamp: Date.now(),
        })
      },
      fail: reject,
    } as UniApp.GetLocationOptions & {
      altitude: boolean
      isHighAccuracy: boolean
      highAccuracyExpireTime: number
      timeout: number
    })
  })

export const getCurrentLocation = async () => {
  await ensureLocationPermission()
  return rawGetCurrentLocation()
}

export const collectStableLocation = async (
  sampleSize = 6,
  interval = 750,
  onSample?: (point: GeoPoint, index: number) => void,
  shouldCancel?: () => boolean,
) => {
  const points: GeoPoint[] = []
  await ensureLocationPermission()

  let lastError: unknown
  for (let index = 0; index < sampleSize; index += 1) {
    if (shouldCancel?.()) {
      break
    }
    try {
      const point = await rawGetCurrentLocation()
      points.push(point)
      onSample?.(point, points.length)
    } catch (error) {
      lastError = error
    }

    if (index < sampleSize - 1 && !shouldCancel?.()) {
      await sleep(interval)
    }
  }

  if (!points.length) {
    throw lastError || new Error('定位失败')
  }

  return averageStableLocation(points)
}
