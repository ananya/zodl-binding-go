#ifndef ZODL_ZCASH_H
#define ZODL_ZCASH_H

#include <stdint.h>

int32_t zodl_zcash_address_is_valid(const char *input);
int32_t zodl_zcash_address_network(const char *input, char **out_json);
int32_t zodl_zcash_address_kind(const char *input, char **out_json);
int32_t zodl_zcash_address_normalize(const char *input, char **out_str);

int32_t zodl_zcash_zip321_parse(const char *uri, char **out_json);
int32_t zodl_zcash_zip321_render(const char *json_spec, char **out_str);

char *zodl_zcash_last_error_message(void);
void zodl_zcash_string_free(char *ptr);
void zodl_zcash_error_message_free(char *ptr);

#endif

