# Saga

## Состояния (status) Shipment
- `NEW` — создана, но ещё не обработана
- `PAID` — оплата прошла
- `DONE` — процесс полностью завершён
- `CANCELLED` — процесс отменён из-за ошибки (в данном случае из-за оплаты)

## Участники процесса
- **ShipmentsService** — оркестратор Saga
- **ReservationManager** — резервирование ресурсов
- **PaymentProcessor** — “оплата"
- **ShipmentRepository** — хранение shipment и статуса

## API
1) `POST /api/shipments`  
   Создаёт shipment со статусом `NEW`.

2) `POST /api/shipments/{id}/process`  
   Запускает Saga обработки shipment по `id`.

## Шаги Saga

### Шаг 0. Create
**Цель:** создать shipment  
**Действие:** `AddShipment`  
**Результат:** `Status = NEW`

### Шаг 1. Reserve
**Цель:** зарезервировать ресурс под shipment  
**Action:** `reservation.Reserve(shipmentID)`  
**Status:** остаётся `NEW` (резерв — отдельный факт, статус пока не меняем)

**Compensation:** `reservation.Cancel(shipmentID)`  
Если отмена резерва не удалась — повторяем попытки (retry), пока не получится или пока не отменён контекст.

### Шаг 2. Pay
**Цель:** провести оплату  
**Action:** `payment.Pay(shipmentID)`
- если успешно → `UpdateStatus(shipmentID, PAID)`
- если ошибка → запускаются компенсации шагов, которые уже прошли

**Compensation:** `UpdateStatus(shipmentID, CANCELLED)`  
(после отмены резерва shipment помечается как отменённый)

### Шаг 3. Finalize
**Цель:** завершить процесс  
**Action:** `UpdateStatus(shipmentID, DONE)`  
**Compensation:** не требуется, потому что это финальное состояние успешного процесса.

## Схема работы

```text
POST /api/shipments
        |
        v
   Shipment: NEW
        |
        v
POST /api/shipments/{id}/process
        |
        v
 [1] Reserve --------------------+
        |                        |
        v                        |
 [2] Pay (OK?) ---- yes ----> Status=PAID
        |                        |
       no                        v
        |                   [3] Finalize
        v                        |
Compensate Reserve (retry)       v
        |                   Status=DONE
        v
Status=CANCELLED
