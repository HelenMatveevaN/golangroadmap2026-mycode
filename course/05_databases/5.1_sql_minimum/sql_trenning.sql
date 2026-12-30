
select 
  u.user_id     user_id,
  sum(o.amount) sum_amount
from users u
join orders o
  on o.user_id = u.user_id
group by u.user_id
order by sum_amount desc
limit 3

select
  o.user_id,
  row_number() over (
    partition by o.user_id
    order by o.order_id
  ) rownum
from orders o

idx for user_id: B-Tree

=========================
sakila=# \dt
sakila=# \d store
=========================
Задание 1: 
Выбрать все магазины (store) и их адреса. 
Вам понадобятся таблицы store (магазины) и 
address (адреса), связанные по полю address_id.

select 
  s.store_id,
  s.address_id,
  a.address
from store s
join address a on s.address_id = a.address_id;
--------------------------
Задание 2: 
Посчитать общее количество фильмов в каталоге (film) 
с помощью агрегатной функции.

select 
  count(film_id)
from film;
--------------------------
Задание 3: Найти среднюю стоимость аренды (rental_rate) фильма.

select 
  avg(rental_rate)
from film;
--------------------------
Задание 4: Вывести список фильмов (title), 
у которых рейтинг (rating) равен 'PG-13', 
а длина (length) больше 120 минут.

select
  title
from film 
where rating = 'PG-13'
  and length > 120;
--------------------------
Задание 5: 
Найти количество клиентов (customer), 
зарегистрированных в каждом магазине (store_id). 
Подсказка: посмотрите структуру таблицы customer 
через \d customer, чтобы узнать имя поля магазина.

select 
  c.store_id,
  count(c.customer_id)
from customer c
group by c.store_id
--------------------------
Задание 6: 
Вывести список всех фильмов (title) и названия их категорий/жанров (name).

select
  f.title,
  c.name
from film f
join film_category fc on fc.film_id = f.film_id
join category c on c.category_id = fc.category_id
--------------------------
Задание 7: 
Найти имена и фамилии всех актеров (first_name, last_name), 
которые снимались в фильме 'ACADEMY DINOSAUR'.

select 
  a.first_name,
  a.last_name
from actor a
join film_actor fa on fa.actor_id = a.actor_id
join film f on f.film_id = fa.film_id
where f.title = 'ACADEMY DINOSAUR';
--------------------------
Задание 8: 
Показать список покупателей (имя first_name, фамилия last_name) 
и общую сумму, которую каждый из них потратил на аренду фильмов.

select
  c.customer_id,
  c.first_name,
  c.last_name,
  coalesce(sum(p.amount),0) as amount
from customer c
left join payment p on p.customer_id = c.customer_id
group by 
  c.customer_id,
  c.first_name,
  c.last_name;
--------------------------
Задание 9: 
Вывести все названия языков (name из таблицы language) 
и количество фильмов на каждом из них.

select
  l.name,
  count(f.film_id)
from language l
left join film f on l.language_id = f.language_id
group by l.language_id;
--------------------------
10. Отделу маркетинга необходимо выявить «неактивных» клиентов, 
чтобы запустить по ним email-рассылку с бонусами. 
Нам нужны те пользователи, которые зарегистрированы в системе, 
но не взяли в аренду ни одного фильма за всё время.

select
  c.customer_id, c.first_name, c.last_name, c.email
from customer c
left join rental r on c.customer_id = r.customer_id
where r.customer_id is null;

более быстрый запрос:

select
  c.customer_id, c.first_name, c.last_name, c.email
from customer c
where not exists (
  select 1
  from rental r
  where c.customer_id = r.customer_id
);
--------------------------
11. найти актера (или актеров, если у них одинаковое количество), 
который снялся в наибольшем количестве фильмов.

select 
  a.first_name,
  a.last_name,
  count(fa.film_id) as total_films
from actor a
join film_actor fa on a.actor_id = fa.actor_id
group by a.actor_id, a.first_name, a.last_name
having count(fa.film_id) = 
  (
    select max(film_count)
    from (
        select count(film_id) as film_count
        from film_actor
        group by actor_id
    ) as sub
  ); 

--42
--------------------------
12. выявить категории фильмов, которые люди берут в аренду чаще всего. 
Нам нужно составить топ категорий по количеству аренд.

with caregory_rental as(
  select
    c.category_id,
    c.name as category_name,
    count(r.rental_id) as count_rental
  from category c
  join film_category fc on fc.category_id = c.category_id
  join film f on f.film_id = fc.film_id
  join inventory i on i.film_id = f.film_id
  join rental r on r.inventory_id = i.inventory_id
  group by c.category_id
) 
select
  cr.category_name,
  cr.count_rental
from caregory_rental cr
order by cr.count_rental desc;
--------------------------
13. найдем топ-5 клиентов, которые взяли в аренду больше всего фильмов, 
и узнаем, сколько всего денег каждый из них потратил в нашем прокате.

with cat_sum as (
  select
  c.customer_id,
  count(p.payment_id) as count_payment,
  sum(p.amount) as sum_amount
from customer c
join payment p on p.customer_id = c.customer_id
group by c.customer_id
)
select
  c.first_name,
  c.last_name,
  cs.count_payment,
  cs.sum_amount
from customer c
join cat_sum cs on cs.customer_id = c.customer_id
order by cs.count_payment desc
limit 5;
--------------------------
14. Генератор безопасных паролей
Пароль должен быть зашифрован и состоять из комбинации их личных данных.

select
  s.first_name,
  s.last_name,
  lower(substring(s.first_name from 1 for 2)) ||
    upper(right(s.last_name, 3)) || 
    extract(year from s.last_update) as temp_password
from staff s;
--------------------------
15. Классификация фильмов по длительности
сегментировать фильмы по их продолжительности 
(length из таблицы film), чтобы добавить на сайт удобные теги-фильтры 
для пользователей.

select
  f.title,
  f.length,
  case 
    when f.length < 60 then 'Короткометражка'
    when f.length between 60 and 120 then 'Стандартный хронометраж'
    when f.length > 120 then 'Эпик / Длинный фильм'
  end as duration_category
from film f
order by f.length;
--------------------------
16. Ранжирование фильмов внутри жанров

select
  c.name as category_name,
  f.title as film_title,
  f.rental_rate,
  dense_rank() over ( //ранги без пропусков, в отличие от rank()
    partition by c.category_id
    order by f.rental_rate desc 
  ) as movie_rank
from category c
join film_category fc on fc.category_id = c.category_id
join film f on f.film_id = fc.film_id;
--------------------------
17. Анализ нарастающего итога выручки

Напишите SQL-запрос, который рассчитывает нарастающий итог (running total) выручки по дням. 

Запрос должен возвращать:
1. Дату платежа (только день, без времени)
2. Сумму выручки за этот конкретный день
3. Нарастающий итог выручки (сумма текущего дня + суммы всех предыдущих дней)

with paym_date as (
  select
    p.payment_date::date as payment_dt,
    sum(amount) as sum_amount
  from payment p
  group by p.payment_date::date
)
select 
  pd.payment_dt,
  pd.sum_amount,
  sum(pd.sum_amount) over (order by pd.payment_dt) as runn_total
from paym_date pd
order by pd.payment_dt;
--------------------------
18. Сравнение с предыдущим месяцем (Lag/Lead

Напишите SQL-запрос, который возвращает:
1. Год и месяц в формате 'YYYY-MM' (или просто дату начала месяца)
2. Выручку за этот месяц
3. Выручку за предыдущий месяц (используйте оконную функцию LAG()

with paym_month as (
  select
    date_trunc('month', p.payment_date)::date as year_month,
    sum(p.amount) as month_sum
  from payment p
  group by date_trunc('month', p.payment_date)::date
)
select
  pm.year_month,
  pm.month_sum,
  lag(pm.month_sum) over (order by pm.year_month) as month_sum_lag
from paym_month pm;
--------------------------
19. Борьба с дубликатами через индексы

Напишите DDL-запрос (команду создания), который добавит в базу данных 
оптимальный составной (композитный) индекс, чтобы ускорить запросы 
следующего вида:

SELECT * FROM payment WHERE staff_id = 1 AND payment_date >= '2005-05-01';

create index index_payment_staff_date on payment (staff_id, payment_date); 
--------------------------
20. Транзакции и целостность данных

begin;

update rental
   set return_date = now()
 where rental_id = 2;

insert into payment (customer_id, staff_id, rental_id, amount, payment_date)
values (1, 2, 2, 10.0, now());

commit;











