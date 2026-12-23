let () =
  let w = read_int () in
  print_endline (if w > 2 && w mod 2 = 0 then "YES" else "NO")
