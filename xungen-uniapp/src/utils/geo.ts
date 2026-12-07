import type { GeoPoint } from '@/types/ancestor'

export const EARTH_RADIUS = 6378137

export const toRadians = (degrees: number) => (degrees * Math.PI) / 180

export const toDegrees = (radians: number) => (radians * 180) / Math.PI

export const normalizeDegrees = (degrees: number) => ((degrees % 360) + 360) % 360

export const calculateDistance = (from: GeoPoint, to: GeoPoint) => {
  const phi1 = toRadians(from.latitude)
  const phi2 = toRadians(to.latitude)
  const deltaPhi = toRadians(to.latitude - from.latitude)
  const deltaLambda = toRadians(to.longitude - from.longitude)

  const a =
    Math.sin(deltaPhi / 2) ** 2 +
    Math.cos(phi1) * Math.cos(phi2) * Math.sin(deltaLambda / 2) ** 2

  const distance = 2 * EARTH_RADIUS * Math.asin(Math.sqrt(a))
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
              content: '请允许定位权限，用于自动定位和腾讯地图选点校准。',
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
      highAccuracyExpireTime: 12000,
      timeout: 12000,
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
  sampleSize = 8,
  interval = 900,
  onSample?: (point: GeoPoint, index: number) => void,
) => {
  const points: GeoPoint[] = []
  await ensureLocationPermission()

  for (let index = 0; index < sampleSize; index += 1) {
    const point = await rawGetCurrentLocation()
    points.push(point)
    onSample?.(point, index + 1)

    if (index < sampleSize - 1) {
      await sleep(interval)
    }
  }

  return averageStableLocation(points)
}
