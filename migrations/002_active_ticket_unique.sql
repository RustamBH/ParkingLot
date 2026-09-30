-- Не больше одного активного билета на номер автомобиля.
-- Защищает от двойного заезда при параллельных запросах.
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tickets_active_plate
    ON tickets(plate_number) WHERE is_active = true;
