create table if not exists products (
  id serial primary key,
  name text not null,
  price_cents integer not null,
  created_at timestamp with time zone default now()
);
