# Capacity management

Reservations acquire a PostgreSQL row lock on the drop. Confirmed and collected orders and unexpired reservations count against production, product and pickup limits. Capacity uses integer units. Holds expire after ten minutes. Request keys are unique. Order items retain a JSON product snapshot. Waitlist processing locks the same drop and creates expiring reservations in arrival order when sufficient capacity exists. Offers stop at the cutoff. Payment simulation is local only.
