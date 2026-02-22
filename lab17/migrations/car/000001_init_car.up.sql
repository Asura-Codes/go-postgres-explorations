CREATE TABLE car_bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    saga_id UUID NOT NULL,
    -- The car "sold-out" cannot be booked. This is the planned failure of the lab.
    car_model VARCHAR(50) NOT NULL CHECK (car_model <> 'sold-out'),
    status VARCHAR(20) NOT NULL DEFAULT 'CONFIRMED',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
