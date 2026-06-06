\c mydb

create table if not exists users (
    id bigserial primary key,
    age integer not null,
    name varchar(500) not null,
    role char(15) not null
);