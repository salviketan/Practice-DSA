#include <stdio.h>


int main()
{
    int input_num = -1;

    int num = input_num;

    int num_len;
    do {
        if (num < 0){
            printf("Number can't be less than zero\n");
            break;
        }
        num_len++;
        num /= 10;
    } while (num > 0);

    printf("lenght of num: %d\n", num_len);
    return 0;
}
